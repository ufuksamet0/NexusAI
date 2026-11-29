#!/bin/bash
# Backup/restore test: memory export via /admin/export (+ pg_dump when DATABASE_URL set).
set -euo pipefail
BASE="${BASE_URL:-http://localhost:8080}"
KEY="${ADMIN_KEY:-}"
if [ -z "$KEY" ]; then echo "ADMIN_KEY (owner) required"; exit 2; fi
OUT="${OUT:-/tmp/nexusai-backup.json}"
curl -sf -H "X-API-Key: $KEY" "$BASE/admin/export" -o "$OUT"
echo "export bytes: $(wc -c < "$OUT")"
python3 - "$OUT" <<'PY'
import sys, json
d = json.load(open(sys.argv[1]))
print("providers:", len(d.get("providers") or []), "models:", len(d.get("models") or []), "usage:", len(d.get("usage") or []), "runs:", len(d.get("runs") or []))
PY
if [ -n "${DATABASE_URL:-}" ]; then
  pg_dump --format=custom --file=/tmp/nexusai-pg.dump "$DATABASE_URL" && echo "pg_dump ok: $(wc -c < /tmp/nexusai-pg.dump) bytes"
else
  echo "pg_dump skipped (DATABASE_URL unset)"
fi
echo BACKUP_OK
