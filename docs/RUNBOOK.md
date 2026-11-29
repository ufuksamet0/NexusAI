# RUNBOOK — Nexus AI

Start: `ADDR=:8080 ALLOW_ANON=true go run .` (services/api). Health: `/healthz`, `/readyz`.
Demo: `BASE_URL=http://localhost:8080 bash scripts/demo.sh`.
Compose: `docker compose -f infra/docker-compose.yml up -d`; migrate: `psql $DATABASE_URL -f migrations/001_init.sql`.
Alerts: 429→raise budget; 503→check /models + provider health; 401/403→rotate key via POST /keys.
Backup: memory is ephemeral (demo); Postgres advanced profile uses pgdata volume + `pg_dump`.

## Backup/restore (verified 2026-11-29)
- Memory: bootstrap owner → `ADMIN_KEY=$KEY scripts/backup.sh` → /tmp/nexusai-backup.json (1960B: 1 prov/3 models/1 usage/1 run). Fresh server → POST /admin/import → providers restored.
- Postgres: matching-version pg_dump via server image (`docker exec pg pg_dump -Fc`): 18KB dump, 31 table/index entries (pg_restore --list). Local pg_dump 16 vs server 17 mismatch documented — use server-image binary.
