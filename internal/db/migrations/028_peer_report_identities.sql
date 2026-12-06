-- BLY-03: reporter identity is encrypted and stored separately from the case
-- file (peer_reports blob). The blob keeps only a one-way hash reference; the
-- encrypted identity lives here, readable only by authorized BK with an audit
-- trail on every access (FR-BLY-03/07).

CREATE TABLE IF NOT EXISTS peer_report_identities (
    report_id TEXT PRIMARY KEY,
    identity_enc TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);