package store

import "context"

// StateAuditEntry is one append-only audit row with its timestamp, for the
// admin/headmaster audit viewer (FR-OPS-05).
type StateAuditEntry struct {
	ActorID   string
	Role      string
	Action    string
	Detail    string
	CreatedAt string
}

// ListStateAudit returns the most recent audit entries (newest first).
func (p *Postgres) ListStateAudit(ctx context.Context, limit int) ([]StateAuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := p.pool.Query(ctx, `
		SELECT actor_id, role, action, COALESCE(detail::text, ''),
		       to_char(created_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD HH24:MI')
		FROM state_audit_log
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]StateAuditEntry, 0)
	for rows.Next() {
		var e StateAuditEntry
		if err := rows.Scan(&e.ActorID, &e.Role, &e.Action, &e.Detail, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}