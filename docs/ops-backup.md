# Operasi: backup, restore drill, uptime alert

Menutup FR-OPS-01/FR-OPS-02 (T0.8). Semua contoh memakai `DATABASE_URL` yang sama
dengan service WESMK. **Pemilik alert:** Developer (rotasi mingguan di `WESMK_USERS`).

## 1. Backup harian

```bash
# cron 02:30 WIB setiap hari
30 2 * * * cd /srv/wesmk && DATABASE_URL="$DATABASE_URL" WESMK_BACKUP_DIR=/srv/backup \
  ./scripts/backup.sh >> /var/log/wesmk-backup.log 2>&1
```

- Format custom `pg_dump`, retensi 30 hari (`WESMK_BACKUP_RETENTION_DAYS`).
- Dump diverifikasi dengan `pg_restore --list` sebelum backup lama dihapus.
- Checksum `.sha256` disimpan di samping dump.
- Backup disimpan di disk terpisah dari volume Postgres, bukan di repo.

## 2. Arsip WAL (RPO 15 menit)

Tambahkan ke `postgresql.conf` (atau `ALTER SYSTEM`):

```
wal_level = replica
archive_mode = on
archive_command = '/srv/wesmk/scripts/pg-wal-archive.sh %p %f'
```

`WESMK_WAL_ARCHIVE_DIR` (default `/var/lib/wesmk/wal-archive`) harus writable oleh user Postgres
dan disalin ke storage lain minimal harian. Tanpa arsip WAL, RPO sama dengan jadwal `pg_dump`
(satu hari), bukan 15 menit.

## 3. Restore drill bulanan

```bash
# cron 04:00 tanggal 1
0 4 1 * * cd /srv/wesmk && DATABASE_URL="$DATABASE_URL" \
  ./scripts/restore-drill.sh >> /var/log/wesmk-restore-drill.log 2>&1
```

- Membuat database `wesmk_restore_drill_<epoch>`, `pg_restore`, menghitung baris
  `students`, `tuition_invoices`, `financial_audit_ledgers`, lalu menghapus database itu.
- Acceptance PRD: drill selesai < 2 jam. Catat waktu akhir di log; bila lewat, uji restore
  ke server baru sesuai §19.13.
- Jangan arahkan drill ke database produksi.

## 4. Uptime alert

```bash
# cron tiap 5 menit
*/5 * * * * WESMK_HEALTH_URL=https://<host>/api/health \
  WESMK_ALERT_WEBHOOK_URL="$ALERT_WEBHOOK" /srv/wesmk/scripts/uptime-check.sh \
  >> /var/log/wesmk-uptime.log 2>&1
```

- Exit non-zero saat `/api/health` bukan 200 (DB/Redis down → 503 `degraded`).
- Webhook menerima `{"text","url","status"}`; pakai kanal yang benar-benar dipantau
  (grup WA developer/ops), bukan webhook tanpa pemilik.
- 5xx aplikasi >1% belum dihitung skrip ini; itu masuk T1.3 (metrics).

## 5. Batasan jujur

- Skrip ini mengasumsikan `pg_dump`, `pg_restore`, dan `psql` client tersedia di host cron.
  Versi klien sebaiknya sama dengan server; bila klien lebih baru (PG17 vs server PG16),
  `restore-drill.sh` mengabaikan satu-satunya error `SET transaction_timeout` yang dikenal.
- Belum ada verifikasi otomatis bahwa arsip WAL bisa diputar ulang (`recovery_target`); drill
  saat ini menguji dump logis, bukan PITR penuh.
- Alert hanya menguji health endpoint; disk >80% dan queue lag menyusul di T1.3.
