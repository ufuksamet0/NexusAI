# Release v0.6.0 — Nexus AI (2026-11-29)

Independent deployable slice. Scope: gateway + routing + ledger + keys(JWT) + cache(PG/Redis) + playground + billing sandbox + MCP minimal + vendor adapters + hardening + web.

## Verify (all actual)

- `cd services/api && go build ./... && go vet ./... && go test ./... -count=1` → 4 pkgs ok.
- `ADDR=:8080 ALLOW_ANON=true go run .` + `scripts/demo.sh` → DEMO_OK (evidence: docs/evidence/demo-2026-11-29.log).
- Bench: `scripts/bench.sh` N=50 → p50 0.47ms p95 0.69ms Apple M2 (docs/evidence/bench-2026-11-29.json + provenance.txt).
- Web: `npm install && npm run build && npm run start` → 4 routes, screenshots docs/screenshots/*.png (real, 1280x720).
- PG (optional): migrations 001+002 → 12+2 tables; write-through + restart-load verified. Redis mirror + NATS JetStream verified ephemeral.

## Deploy

- Minimal: single Go binary, no deps. Advanced: `docker-compose -f infra/docker-compose.yml up -d` + env (.env.example: DATABASE_URL/REDIS_URL/ROUTER_URL/NATS_URL/JWT_SECRET/VENDOR_API_KEY/RATE_LIMIT_RPM).
- Image: services/api/Dockerfile (distroless nonroot).

## Honest limits

No paid vendors (stub-verified only), no OIDC discovery (JWT HS256 local), no OTLP export, no images vendor, single-replica rate limit, bench single-host, video recording = 90s script (docs/DEMO_SCRIPT.md) not a video file.
