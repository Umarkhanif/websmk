-- AKD-13: a class journal (which records teacher attendance) is only valid
-- once at least two distinct pengurus have approved it. One row per approver.

CREATE TABLE IF NOT EXISTS class_journal_approvals (
    classroom_id TEXT NOT NULL,
    journal_date DATE NOT NULL,
    approver_user_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (classroom_id, journal_date, approver_user_id)
);

CREATE INDEX IF NOT EXISTS class_journal_approvals_lookup
    ON class_journal_approvals (classroom_id, journal_date);