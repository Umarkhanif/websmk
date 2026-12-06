package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

// PutPeerReportIdentity stores the encrypted reporter identity separately from
// the case file (FR-BLY-03). The plaintext identity never reaches this layer.
func (p *Postgres) PutPeerReportIdentity(ctx context.Context, reportID, identityEnc string) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO peer_report_identities (report_id, identity_enc)
		VALUES ($1, $2)
		ON CONFLICT (report_id) DO UPDATE SET identity_enc = EXCLUDED.identity_enc
	`, reportID, identityEnc)
	return err
}

// GetPeerReportIdentity returns the encrypted identity for a report. Every read
// is audited (who accessed a reporter identity) for anti-retaliation (FR-BLY-07).
func (p *Postgres) GetPeerReportIdentity(ctx context.Context, reportID, actorID, role string) (string, bool, error) {
	var enc string
	err := p.pool.QueryRow(ctx, `
		SELECT identity_enc FROM peer_report_identities WHERE report_id = $1
	`, reportID).Scan(&enc)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	_ = p.RecordStateAudit(ctx, StateAudit{
		ActorID: actorID, Role: role, Action: "peer_report.identity_access",
		Detail: mustMarshal(map[string]any{"report_id": reportID}),
	})
	return enc, true, nil
}

func mustMarshal(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
