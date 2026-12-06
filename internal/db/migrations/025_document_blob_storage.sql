-- Files move to S3-compatible object storage; the row keeps metadata and a key.
-- backend='db' rows still read from the old BYTEA column until migration runs.
ALTER TABLE document_blobs ADD COLUMN IF NOT EXISTS storage_key TEXT NOT NULL DEFAULT '';
ALTER TABLE document_blobs ADD COLUMN IF NOT EXISTS backend TEXT NOT NULL DEFAULT 'db';
CREATE INDEX IF NOT EXISTS document_blobs_backend_idx ON document_blobs (backend) WHERE backend = 'db';
