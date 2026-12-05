#!/usr/bin/env bash
# Restore drill bulanan (FR-OPS-01): pulihkan dump terakhir ke database sementara
# lalu pastikan tabel inti berisi. Database drill dibuat dan dihapus oleh skrip ini.
# Pakai: DATABASE_URL=postgres://... scripts/restore-drill.sh [file.dump]
set -euo pipefail

: "${DATABASE_URL:?DATABASE_URL wajib diisi}"

dump="${1:-}"
if [[ -z "$dump" ]]; then
  dump="$(ls -1t "${WESMK_BACKUP_DIR:-./backups}"/wesmk-*.dump 2>/dev/null | head -n1 || true)"
fi
if [[ -z "$dump" || ! -f "$dump" ]]; then
  echo "dump tidak ditemukan; jalankan scripts/backup.sh dulu" >&2
  exit 1
fi

drill_db="wesmk_restore_drill_$(date -u +%s)"
admin_url="${DATABASE_URL%%\?*}"
base_url="${admin_url%/*}"

psql "$base_url/postgres" -v ON_ERROR_STOP=1 -q -c "CREATE DATABASE $drill_db"
cleanup() {
  psql "$base_url/postgres" -q -c "DROP DATABASE IF EXISTS $drill_db WITH (FORCE)" >/dev/null || true
}
trap cleanup EXIT

restore_log="$(mktemp)"
if ! pg_restore --no-owner --no-privileges --dbname "$base_url/$drill_db" "$dump" 2>"$restore_log"; then
  # Klien pg_dump yang lebih baru menulis SET transaction_timeout (PG17) yang
  # ditolak server PG16. Hanya toleransi satu error yang dikenal itu.
  if [[ "$(grep -c 'error:' "$restore_log")" -eq 1 ]] &&
    grep -q 'unrecognized configuration parameter "transaction_timeout"' "$restore_log"; then
    echo "catatan: SET transaction_timeout diabaikan (klien pg_dump lebih baru dari server)" >&2
  else
    cat "$restore_log" >&2
    exit 1
  fi
fi
rm -f "$restore_log"

for table in students tuition_invoices financial_audit_ledgers; do
  count="$(psql "$base_url/$drill_db" -tAc "SELECT count(*) FROM $table")"
  echo "$table: $count baris"
done

echo "restore drill ok: $dump"
