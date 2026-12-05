#!/usr/bin/env bash
# Backup harian Postgres WESMK (FR-OPS-01).
# Pakai: DATABASE_URL=postgres://... scripts/backup.sh [dir-tujuan]
# Retensi default 30 hari; hapus file lama setelah dump baru valid.
set -euo pipefail

: "${DATABASE_URL:?DATABASE_URL wajib diisi}"

backup_dir="${1:-${WESMK_BACKUP_DIR:-./backups}}"
retention_days="${WESMK_BACKUP_RETENTION_DAYS:-30}"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
file="$backup_dir/wesmk-$stamp.dump"

mkdir -p "$backup_dir"
pg_dump --format=custom --no-owner --no-privileges --file="$file.part" "$DATABASE_URL"
mv "$file.part" "$file"
sha256sum "$file" >"$file.sha256"

# Dump harus bisa dibaca; kalau tidak, skrip gagal dan backup lama tidak dihapus.
pg_restore --list "$file" >/dev/null

find "$backup_dir" -name 'wesmk-*.dump' -type f -mtime "+$retention_days" -delete
find "$backup_dir" -name 'wesmk-*.dump.sha256' -type f -mtime "+$retention_days" -delete

echo "backup ok: $file"
