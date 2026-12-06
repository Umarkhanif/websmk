package store

import (
	"context"
)

// PeerMessage is one anonymous thread message (FR-BLY-06).
type PeerMessage struct {
	SenderRole string
	Message    string
	CreatedAt  string
}

// PostPeerReportMessage appends a message to a report thread. senderRole is
// REPORTER or BK; the reporter is never identified here.
func (p *Postgres) PostPeerReportMessage(ctx context.Context, reportID, senderRole, message string) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO peer_report_messages (report_id, sender_role, message)
		VALUES ($1, $2, $3)
	`, reportID, senderRole, message)
	return err
}

// ListPeerReportMessages returns a report thread. Access is audited (who read a
// bullying thread) for anti-retaliation (FR-BLY-07).
func (p *Postgres) ListPeerReportMessages(ctx context.Context, reportID, actorID, role string) ([]PeerMessage, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT sender_role, message,
		       to_char(created_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD HH24:MI')
		FROM peer_report_messages
		WHERE report_id = $1
		ORDER BY created_at ASC
	`, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PeerMessage, 0)
	for rows.Next() {
		var m PeerMessage
		if err := rows.Scan(&m.SenderRole, &m.Message, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	detail := mustMarshal(map[string]any{"report_id": reportID})
	_ = p.RecordStateAudit(ctx, StateAudit{
		ActorID: actorID, Role: role, Action: "peer_report.thread_access", Detail: detail,
	})
	return out, nil
}
