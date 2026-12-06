package store

import (
	"context"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

type memoryBlobStore struct{ files map[string][]byte }

func (m *memoryBlobStore) Put(_ context.Context, key, _ string, data []byte) error {
	m.files[key] = append([]byte(nil), data...)
	return nil
}
func (m *memoryBlobStore) Get(_ context.Context, key string) ([]byte, error) {
	data, ok := m.files[key]
	if !ok {
		return nil, ErrBlobNotFound
	}
	return data, nil
}
func (m *memoryBlobStore) Delete(_ context.Context, key string) error {
	delete(m.files, key)
	return nil
}

func TestDocumentBlobsUseObjectStoreAndMigrateLegacyRows(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	objects := &memoryBlobStore{files: map[string][]byte{}}
	service := NewPostgres(pool, WithBlobStore(objects))

	id, err := service.PutDocumentBlob(ctx, "application/pdf", []byte("baru"))
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if mime, data, err := service.DocumentBlob(ctx, id); err != nil || mime != "application/pdf" || string(data) != "baru" {
		t.Fatalf("get = %q %q %v", mime, data, err)
	}

	var legacyID string
	if err := pool.QueryRow(ctx, `INSERT INTO document_blobs (mime_type, size_bytes, data) VALUES ('text/plain', 4, 'lama') RETURNING id::text`).Scan(&legacyID); err != nil {
		t.Fatalf("insert legacy: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM document_blobs WHERE id = $1::uuid OR id = $2::uuid`, id, legacyID)
	})
	moved, err := service.MigrateDocumentBlobs(ctx, 10)
	if err != nil || moved < 1 {
		t.Fatalf("migrate = %d, %v", moved, err)
	}
	var backend, key string
	if err := pool.QueryRow(ctx, `SELECT backend, storage_key FROM document_blobs WHERE id = $1::uuid`, legacyID).Scan(&backend, &key); err != nil {
		t.Fatalf("read row: %v", err)
	}
	if backend != "s3" || key == "" || string(objects.files[key]) != "lama" {
		t.Fatalf("legacy not migrated: backend=%q key=%q data=%q", backend, key, objects.files[key])
	}
	if _, data, err := service.DocumentBlob(ctx, legacyID); err != nil || string(data) != "lama" {
		t.Fatalf("legacy read = %q %v", data, err)
	}
}
