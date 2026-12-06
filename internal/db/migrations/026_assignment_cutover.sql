-- T1.4 cutover tugas (slice 1: shadow target).
-- Sumber kebenaran masih blob app_state. Tabel di bawah diisi oleh syncDomain
-- (shadow write) setiap boot & mutasi. Pembacaan beralih ke tabel pada slice
-- dual-read berikutnya lewat flag WESMK_DOMAIN_TASKS (default mati).
-- Asal-usul: AddAssignment/SubmitStudentTask (blob assignments/taskSubmissions)
-- -> tabel assignments/assignment_submissions -> builder tugas (slice berikutnya).

CREATE TABLE IF NOT EXISTS assignments (
    app_id TEXT PRIMARY KEY,
    class_name TEXT NOT NULL DEFAULT '',
    subject_name TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    due_date TEXT NOT NULL DEFAULT '',
    teacher_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS app_id TEXT;
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS task_title TEXT NOT NULL DEFAULT '';
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS file_name TEXT NOT NULL DEFAULT '';
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS file_size_kb INT NOT NULL DEFAULT 0;
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS blob_id TEXT NOT NULL DEFAULT '';
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS mime_type TEXT NOT NULL DEFAULT '';
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'TERKIRIM';
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS score INT;
ALTER TABLE assignment_submissions ADD COLUMN IF NOT EXISTS graded_at TIMESTAMPTZ;

-- Idempotensi shadow: satu baris per app_id tugas. NULL (baris lama tanpa app_id)
-- tetap diperbolehkan berulang oleh indeks unik Postgres.
CREATE UNIQUE INDEX IF NOT EXISTS assignment_submissions_app_id_key
    ON assignment_submissions (app_id);