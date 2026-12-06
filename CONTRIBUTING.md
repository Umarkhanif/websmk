# Panduan Kontribusi — WESMK

Terima kasih ingin mengembangkan WESMK. Dokumen ini rujukan singkat untuk developer baru.
Baca juga: `README.md` (setup), `AGENTS.md` (aturan kerja + style visual), `docs/PETA-PROYEK.md` (peta), `docs/PRD.md` (kebutuhan).

## 1. Prasyarat
- Go 1.26+, `templ` (`go run github.com/a-h/templ/cmd/templ@v0.3.1070`), PostgreSQL 16, Redis 7.
- Docker (opsional) untuk Postgres/Redis lokal.

## 2. Menjalankan (dev)
```bash
docker compose up -d          # Postgres+Redis
cp .env.example .env          # lalu sesuaikan
go run github.com/a-h/templ/cmd/templ@v0.3.1070 generate
PORT=3001 go run ./cmd/wesmk
```
Buka http://localhost:3001. Akun bootstrap ada di `WESMK_USERS` (`.env`).

## 3. Verifikasi wajib sebelum selesai
```bash
go vet ./... && go test ./...
```
- Migrasi baru: `internal/db/migrations/NNN_*.sql` (idempoten, `CREATE TABLE IF NOT EXISTS`). Jangan edit migrasi yang sudah applied.
- Setelah ubah `.templ`: regenerate (`templ generate`) lalu build.
- Jangan tinggalkan fitur setengah; satu agregat per PR.

## 4. Alur kerja Git
- Commit per task via pathspec (jangan `git add -A` di repo multi-sesi):
  `git add <file...> && git commit -m "<pesan>" -- <file...>`
- Pesan commit ringkas, gaya imperatif (mis. `feat(fin): ...`, `fix(pkl): ...`, `docs(prd): ...`).
- Push ke `origin/main`. Jangan commit secret (`.env` sudah di-gitignore).
- Dilarang perintah destruktif (`reset --hard`, `clean`, `checkout --`) tanpa izin.

## 5. Menambah kebutuhan (FR)
1. Catat di `docs/PRD.md` §8 (tabel FR) dengan status ⬜.
2. Implementasi + test.
3. Update status ke ✅/🔶 dan §15 tracker bila milestone berubah.

## 6. Keamanan & data (WAJIB)
- Uang, PIN, OTP, HMAC, kunci jawaban, rubrik = **server-side**.
- `financial_audit_ledgers` append-only — jangan UPDATE/DELETE.
- Jangan simpan data sensitif di browser/state client.
- Jangan commit secret/API key.

## 7. Stack terkunci
Go + templ/HTMX + Alpine + PostgreSQL + Redis. **Jangan** reintroduce React/Vite/Tailwind. CSS ditulis tangan di `internal/ui/assets/`. Dependency frontend baru dilarang; dependency Go baru hanya bila perlu (diskusikan dulu).

## 8. Dokumen penting
- `docs/PETA-PROYEK.md` — arsitektur & status.
- `docs/PRD.md` — 134 FR + milestone M0–M6.
- `docs/runbook-cutover.md` — cutover & rollback domain.
- `docs/ops-backup.md`, `docs/ops-keys.md` — operasional.
- `docs/production-readiness.md` — kesiapan produksi.
- `docs/pelajaran/` — catatan bug nyata.