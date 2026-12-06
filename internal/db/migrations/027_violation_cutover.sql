-- T1.5 cutover pelanggaran (slice 1: shadow target).
-- Sumber kebenaran masih blob app_state. Tabel student_violations diisi oleh
-- syncDomain (shadow write). Pembacaan beralih ke tabel pada slice dual-read
-- berikutnya lewat flag WESMK_DOMAIN_VIOLATIONS (default mati).
-- Asal-usul: AddManualViolation / gate tap (blob violations)
-- -> student_violations -> buildDisciplinePortal (slice berikutnya).

ALTER TABLE student_violations ADD COLUMN IF NOT EXISTS app_id TEXT;
ALTER TABLE student_violations ADD COLUMN IF NOT EXISTS student_name TEXT NOT NULL DEFAULT '';
ALTER TABLE student_violations ADD COLUMN IF NOT EXISTS article_code TEXT NOT NULL DEFAULT '';
ALTER TABLE student_violations ADD COLUMN IF NOT EXISTS article_title TEXT NOT NULL DEFAULT '';
ALTER TABLE student_violations ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'TERCATAT';
ALTER TABLE student_violations ADD COLUMN IF NOT EXISTS summon_letter_hash TEXT NOT NULL DEFAULT '';

-- Idempotensi shadow: satu baris per app_id pelanggaran. NULL (baris lama tanpa
-- app_id, mis. dari gerbang) tetap diperbolehkan berulang oleh indeks unik.
CREATE UNIQUE INDEX IF NOT EXISTS student_violations_app_id_key
    ON student_violations (app_id);