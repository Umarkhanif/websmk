package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"wesmk/internal/model"
	"wesmk/internal/secure"
)

// ErrNoState is returned when the school state has not been initialized yet.
var ErrNoState = errors.New("app_state is empty")

// BlobStore is the object-storage side of document uploads.
type BlobStore interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

type Postgres struct {
	pool      *pgxpool.Pool
	mfaCipher *secure.Cipher
	blobStore BlobStore

	// stateCache holds the single app_state row between reads. Writes go
	// through this same struct, so the cache is invalidated there and can
	// never serve a snapshot older than the last write by this process.
	stateMu     sync.RWMutex
	stateData   []byte
	stateLoaded bool
	stateErr    error

	// yearCache holds the active academic year between reads (see
	// activeYearTTL in masterdata.go).
	yearMu     sync.RWMutex
	yearCached AcademicYear
	yearOK     bool
	yearAt     time.Time
}

type Option func(*Postgres)

// WithMFACipher enables encryption for TOTP secrets written by this store.
func WithMFACipher(cipher *secure.Cipher) Option {
	return func(p *Postgres) { p.mfaCipher = cipher }
}

// WithBlobStore moves new document uploads out of Postgres. Existing rows stay
// readable from BYTEA until MigrateDocumentBlobs moves them.
func WithBlobStore(store BlobStore) Option {
	return func(p *Postgres) { p.blobStore = store }
}

func NewPostgres(pool *pgxpool.Pool, options ...Option) *Postgres {
	p := &Postgres{pool: pool}
	for _, option := range options {
		option(p)
	}
	return p
}

func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

const userColumns = `id, identifier, full_name, role, phone_wa, avatar_url,
	COALESCE(student_profile_id, ''), attributes, password_hash, is_active,
	totp_secret, totp_enabled`

func (p *Postgres) scanUser(row pgx.Row) (*model.User, error) {
	var user model.User
	var attributes []byte

	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.Role,
		&user.PhoneWA,
		&user.AvatarURL,
		&user.StudentProfileID,
		&attributes,
		&user.PasswordHash,
		&user.IsActive,
		&user.TOTPSecret,
		&user.TOTPEnabled,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user.Attributes = map[string]any{}
	if len(attributes) > 0 {
		if err := json.Unmarshal(attributes, &user.Attributes); err != nil {
			return nil, fmt.Errorf("decode user attributes: %w", err)
		}
	}
	if user.TOTPSecret != "" {
		if secure.IsEncrypted(user.TOTPSecret) && p.mfaCipher == nil {
			return nil, errors.New("TOTP secret is encrypted but no MFA key is configured")
		}
		if p.mfaCipher != nil {
			secret, err := p.mfaCipher.Decrypt(user.TOTPSecret)
			if err != nil {
				return nil, err
			}
			user.TOTPSecret = secret
		}
	}
	return &user, nil
}

func (p *Postgres) UpsertUser(ctx context.Context, user *model.User) error {
	attributes, err := json.Marshal(user.Attributes)
	if err != nil {
		return err
	}
	phone := model.NormalizePhone(user.PhoneWA)

	_, err = p.pool.Exec(ctx, `
		INSERT INTO users
			(id, identifier, full_name, role, phone_wa, avatar_url, student_profile_id, attributes, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8::jsonb, $9)
		ON CONFLICT (identifier) DO UPDATE SET
			full_name = EXCLUDED.full_name,
			role = EXCLUDED.role,
			phone_wa = EXCLUDED.phone_wa,
			avatar_url = EXCLUDED.avatar_url,
			student_profile_id = EXCLUDED.student_profile_id,
			attributes = EXCLUDED.attributes,
			password_hash = EXCLUDED.password_hash,
			updated_at = now()
	`,
		user.ID, user.Username, user.FullName, user.Role, phone, user.AvatarURL,
		user.StudentProfileID, string(attributes), user.PasswordHash,
	)
	return err
}

func (p *Postgres) UserByIdentifier(ctx context.Context, identifier string) (*model.User, error) {
	row := p.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE identifier = $1`, identifier)
	return p.scanUser(row)
}

func (p *Postgres) UserByID(ctx context.Context, id string) (*model.User, error) {
	row := p.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id)
	return p.scanUser(row)
}

func (p *Postgres) ParentByPhone(ctx context.Context, normalizedPhone string) (*model.User, error) {
	row := p.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE role = 'parent' AND phone_wa = $1 LIMIT 1`, normalizedPhone)
	return p.scanUser(row)
}

// UserByPhone finds one active account for password recovery, regardless of
// role. Inactive accounts are treated as unknown so recovery cannot revive them.
func (p *Postgres) UserByPhone(ctx context.Context, normalizedPhone string) (*model.User, error) {
	row := p.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE phone_wa = $1 AND is_active ORDER BY id LIMIT 1`, normalizedPhone)
	return p.scanUser(row)
}

func (p *Postgres) DeleteDemoUsers(ctx context.Context) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM users WHERE is_demo = true`)
	return err
}

func (p *Postgres) GetState(ctx context.Context) (json.RawMessage, error) {
	p.stateMu.RLock()
	if p.stateLoaded {
		data, err := p.stateData, p.stateErr
		p.stateMu.RUnlock()
		return cloneState(data), err
	}
	p.stateMu.RUnlock()

	var data []byte
	err := p.pool.QueryRow(ctx, `SELECT data FROM app_state WHERE id = 1`).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		p.cacheState(nil, nil)
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.cacheState(data, nil)
	return json.RawMessage(cloneState(data)), nil
}

func (p *Postgres) cacheState(data []byte, err error) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.stateData = cloneState(data)
	p.stateErr = err
	p.stateLoaded = true
}

func (p *Postgres) invalidateStateCache() {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.stateData = nil
	p.stateErr = nil
	p.stateLoaded = false
}

func cloneState(data []byte) []byte {
	if data == nil {
		return nil
	}
	out := make([]byte, len(data))
	copy(out, data)
	return out
}

// StateAudit describes who performed a state mutation.
type StateAudit struct {
	ActorID string
	Role    string
	Action  string
	Detail  json.RawMessage
}

// UpdateState locks the single state row, applies mutate, and saves the result
// in one transaction. Server-authoritative writes (quiz, exam, payments) use
// this so two requests cannot overwrite each other's changes.
func (p *Postgres) UpdateState(ctx context.Context, mutate func(json.RawMessage) (json.RawMessage, error)) (json.RawMessage, error) {
	return p.UpdateStateAudited(ctx, StateAudit{}, mutate)
}

// UpdateStateAudited is UpdateState plus an append-only audit row written in the
// same transaction, so a state change can never exist without its audit trail.
func (p *Postgres) UpdateStateAudited(ctx context.Context, audit StateAudit, mutate func(json.RawMessage) (json.RawMessage, error)) (json.RawMessage, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var data []byte
	if err := tx.QueryRow(ctx, `SELECT data FROM app_state WHERE id = 1 FOR UPDATE`).Scan(&data); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNoState
		}
		return nil, err
	}

	updated, err := mutate(json.RawMessage(data))
	if err != nil {
		return nil, err
	}
	if !json.Valid(updated) {
		return nil, errors.New("state is not valid JSON")
	}

	if _, err := tx.Exec(ctx, `UPDATE app_state SET data = $1::jsonb, updated_at = now() WHERE id = 1`, string(updated)); err != nil {
		return nil, err
	}

	detail := audit.Detail
	if len(detail) == 0 || !json.Valid(detail) {
		detail = json.RawMessage(`{}`)
	}
	action := audit.Action
	if action == "" {
		action = "state.update"
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO state_audit_log (actor_user_id, actor_role, action, detail) VALUES ($1, $2, $3, $4::jsonb)`,
		audit.ActorID, audit.Role, action, string(detail)); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	p.cacheState(updated, nil)
	return updated, nil
}

// RecordStateAudit writes a standalone audit entry for direct state writes that
// do not go through UpdateStateAudited (reset and raw snapshot saves).
func (p *Postgres) RecordStateAudit(ctx context.Context, audit StateAudit) error {
	detail := audit.Detail
	if len(detail) == 0 || !json.Valid(detail) {
		detail = json.RawMessage(`{}`)
	}
	action := audit.Action
	if action == "" {
		action = "state.write"
	}
	_, err := p.pool.Exec(ctx,
		`INSERT INTO state_audit_log (actor_user_id, actor_role, action, detail) VALUES ($1, $2, $3, $4::jsonb)`,
		audit.ActorID, audit.Role, action, string(detail))
	return err
}

func (p *Postgres) PutState(ctx context.Context, data json.RawMessage) error {
	if !json.Valid(data) {
		return errors.New("state is not valid JSON")
	}
	_, err := p.pool.Exec(ctx, `
		INSERT INTO app_state (id, data) VALUES (1, $1::jsonb)
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data, updated_at = now()
	`, string(data))
	if err != nil {
		return err
	}
	p.cacheState(data, nil)
	return nil
}

func (p *Postgres) ResetState(ctx context.Context) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM app_state WHERE id = 1`)
	if err != nil {
		return err
	}
	p.invalidateStateCache()
	return nil
}

func (p *Postgres) HasState(ctx context.Context) (bool, error) {
	var exists bool
	err := p.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM app_state WHERE id = 1)`).Scan(&exists)
	return exists, err
}

// ErrBlobNotFound is returned when a document blob does not exist.
var ErrBlobNotFound = errors.New("document blob not found")

// PutDocumentBlob stores validated file bytes and returns its generated UUID.
func (p *Postgres) PutDocumentBlob(ctx context.Context, mimeType string, data []byte) (string, error) {
	if p.blobStore == nil {
		var id string
		err := p.pool.QueryRow(ctx,
			`INSERT INTO document_blobs (mime_type, size_bytes, data) VALUES ($1, $2, $3) RETURNING id::text`,
			mimeType, len(data), data).Scan(&id)
		return id, err
	}
	key, err := newBlobKey()
	if err != nil {
		return "", err
	}
	if err := p.blobStore.Put(ctx, key, mimeType, data); err != nil {
		return "", err
	}
	var id string
	if err := p.pool.QueryRow(ctx,
		`INSERT INTO document_blobs (mime_type, size_bytes, data, storage_key, backend)
		 VALUES ($1, $2, ''::bytea, $3, 's3') RETURNING id::text`,
		mimeType, len(data), key).Scan(&id); err != nil {
		_ = p.blobStore.Delete(ctx, key)
		return "", err
	}
	return id, nil
}

func newBlobKey() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("buat kunci objek: %w", err)
	}
	return "documents/" + hex.EncodeToString(buf), nil
}

// DeleteDocumentBlob removes an orphaned upload when the document record could
// not be created.
func (p *Postgres) DeleteDocumentBlob(ctx context.Context, id string) error {
	var key string
	_ = p.pool.QueryRow(ctx, `SELECT storage_key FROM document_blobs WHERE id = $1::uuid`, id).Scan(&key)
	_, err := p.pool.Exec(ctx, `DELETE FROM document_blobs WHERE id = $1::uuid`, id)
	if err == nil && key != "" && p.blobStore != nil {
		if deleteErr := p.blobStore.Delete(ctx, key); deleteErr != nil {
			return deleteErr
		}
	}
	return err
}

// DocumentBlob loads a stored file for an authorized reader.
func (p *Postgres) DocumentBlob(ctx context.Context, id string) (string, []byte, error) {
	var mimeType, key string
	var data []byte
	err := p.pool.QueryRow(ctx,
		`SELECT mime_type, COALESCE(storage_key, ''), data FROM document_blobs WHERE id = $1::uuid`, id).Scan(&mimeType, &key, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrBlobNotFound
	}
	if err != nil {
		return "", nil, err
	}
	if key != "" {
		if p.blobStore == nil {
			return "", nil, errors.New("object storage tidak dikonfigurasi untuk blob ini")
		}
		data, err = p.blobStore.Get(ctx, key)
	}
	return mimeType, data, err
}

// MigrateDocumentBlobs copies legacy BYTEA rows into object storage. The row is
// updated only after the upload succeeds, and the old data is kept as a safety
// copy so a failed rollout can still read every document.
func (p *Postgres) MigrateDocumentBlobs(ctx context.Context, batch int) (int, error) {
	if p.blobStore == nil {
		return 0, nil
	}
	if batch <= 0 {
		batch = 25
	}
	migrated := 0
	for {
		rows, err := p.pool.Query(ctx, `
			SELECT id::text, mime_type, data FROM document_blobs
			WHERE backend = 'db' AND storage_key = ''
			ORDER BY created_at LIMIT $1`, batch)
		if err != nil {
			return migrated, err
		}
		type legacy struct {
			id, mime string
			data     []byte
		}
		var items []legacy
		for rows.Next() {
			var item legacy
			if err := rows.Scan(&item.id, &item.mime, &item.data); err != nil {
				rows.Close()
				return migrated, err
			}
			items = append(items, item)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return migrated, err
		}
		if len(items) == 0 {
			return migrated, nil
		}
		for _, item := range items {
			key := "documents/" + item.id
			if err := p.blobStore.Put(ctx, key, item.mime, item.data); err != nil {
				return migrated, err
			}
			if _, err := p.pool.Exec(ctx, `
				UPDATE document_blobs SET storage_key = $2, backend = 's3' WHERE id = $1::uuid`, item.id, key); err != nil {
				return migrated, err
			}
			migrated++
		}
	}
}
