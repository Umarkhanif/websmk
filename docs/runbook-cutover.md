# Runbook Cutover & Rollback Domain

**Untuk:** operator/developer saat mengaktifkan cutover blob → tabel per agregat.
**Prinsip:** satu agregat per PR; blob tetap sumber kebenaran sampai flag dinyalakan;
rollback = matikan flag, blob tidak pernah diubah.

## Flag domain (default aman)

| Env | Default | Efek |
|---|---|---|
| `WESMK_DOMAIN_STUDENT_PROFILE` | true | baca profil siswa dari tabel |
| `WESMK_DOMAIN_FINANCE` | true | baca tagihan & ledger dari tabel |
| `WESMK_DOMAIN_ATTENDANCE` | true | baca presensi dari tabel |
| `WESMK_DOMAIN_EXAM` | true | baca bank soal & sesi dari tabel |
| `WESMK_DOMAIN_PKL_BKK` | true | baca PKL/BKK dari tabel |
| `WESMK_DOMAIN_TASKS` | **false** | baca tugas dari tabel (shadow selalu ditulis) |
| `WESMK_DOMAIN_VIOLATIONS` | **false** | baca pelanggaran dari tabel (shadow selalu ditulis) |

Shadow write (`syncDomain`) selalu jalan tiap boot & mutasi, jadi tabel domain tidak
pernah basi walau flag mati.

## Urutan cutover satu agregat

1. **Shadow** — migrasi + `syncDomain` menulis ke tabel (flag OFF). Verifikasi baris terisi.
2. **Backfill** — boot mengisi tabel dari blob; cek jumlah & total cocok.
3. **Dual-read** — nyalakan flag di staging; jalankan paralel blob vs tabel, **diff harus 0**.
4. **Cutover** — nyalakan flag di produksi; pantau 5xx & log `[tasks]`/`[violations]`.
5. **Hypercare** — 2 minggu; siap rollback.

## Rollback (gagal / diff > 0)

1. Set `WESMK_DOMAIN_TASKS=false` (atau flag terkait) di environment.
2. Restart service. Blob tidak disentuh; UI kembali baca blob.
3. Tabel domain tetap utuh sebagai arsip; perbaiki diff sebelum menyalakan lagi.

## Verifikasi

- `curl -s /api/health` → `status: ok`.
- Shadow: `SELECT count(*) FROM assignments / student_violations WHERE app_id IS NOT NULL`.
- Test: `go test ./...` (integrasi butuh `WESMK_TEST_DATABASE_URL`).
- No-go: diff > 0, restore gagal, 5xx > 1%, atau P0/P1 terbuka.