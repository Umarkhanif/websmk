#!/usr/bin/env bash
# Uptime check /api/health (FR-OPS-02). Exit 1 saat degraded.
# Alert opsional: WESMK_ALERT_WEBHOOK_URL menerima POST JSON {text, url, status}.
# Jadwalkan tiap 5 menit lewat cron/systemd timer.
set -euo pipefail

url="${WESMK_HEALTH_URL:-http://127.0.0.1:3001/api/health}"
body_file="$(mktemp)"
trap 'rm -f "$body_file"' EXIT
code="$(curl -sS -o "$body_file" -w '%{http_code}' --max-time 10 "$url" 2>/dev/null || true)"
[[ -n "$code" ]] || code="000"

if [[ "$code" == "200" ]]; then
  echo "health ok: $url"
  exit 0
fi

body="$(cat "$body_file" 2>/dev/null || true)"
message="WESMK health $code di $url: ${body:-tanpa respons}"
echo "$message" >&2

if [[ -n "${WESMK_ALERT_WEBHOOK_URL:-}" ]]; then
  payload="{\"text\":\"WESMK health $code: $url\",\"url\":\"$url\",\"status\":\"$code\"}"
  curl -sS --max-time 10 -X POST -H 'Content-Type: application/json' -d "$payload" "$WESMK_ALERT_WEBHOOK_URL" >/dev/null || true
fi

exit 1
