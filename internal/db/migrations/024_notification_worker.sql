-- Retry and dead-letter bookkeeping for the notification worker.
ALTER TABLE notification_queues ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0;
ALTER TABLE notification_queues ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE notification_queues ADD COLUMN IF NOT EXISTS claimed_at TIMESTAMPTZ;
ALTER TABLE notification_queues ADD COLUMN IF NOT EXISTS sent_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS notification_queues_pending_idx
    ON notification_queues (next_attempt_at)
    WHERE status = 'PENDING';

-- A worker that crashed mid-send leaves rows PROCESSING; let the sweep retry
-- them after this many minutes instead of losing the message forever.
CREATE INDEX IF NOT EXISTS notification_queues_processing_idx
    ON notification_queues (claimed_at)
    WHERE status = 'PROCESSING';
