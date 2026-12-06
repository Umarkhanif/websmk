-- BLY-06: anonymous two-way messages between a reporter (identified only by
-- their tracking code) and BK. The reporter's identity is never in the thread.

CREATE TABLE IF NOT EXISTS peer_report_messages (
    id BIGSERIAL PRIMARY KEY,
    report_id TEXT NOT NULL,
    sender_role TEXT NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS peer_report_messages_report_idx
    ON peer_report_messages (report_id, created_at);