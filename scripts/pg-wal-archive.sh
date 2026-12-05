#!/usr/bin/env bash
# archive_command Postgres untuk arsip WAL (RPO 15 menit, FR-OPS-01).
# Dipanggil Postgres, bukan manual: archive_command = 'scripts/pg-wal-archive.sh %p %f'
# WAL_SHIP_DIR harus sama untuk semua proses Postgres dan sudah ada.
set -euo pipefail

src="${1:?path WAL sumber}"
name="${2:?nama file WAL}"
destination="${WESMK_WAL_ARCHIVE_DIR:-/var/lib/wesmk/wal-archive}"

[[ -f "$src" ]] || exit 1
mkdir -p "$destination"
# Salin dulu ke nama sementara agar Postgres tidak menganggap arsip valid setengah jadi.
cp "$src" "$destination/.$name.part"
mv "$destination/.$name.part" "$destination/$name"
