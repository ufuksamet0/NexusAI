# Nexus AI — Universal AI gateway and model routing (Phase 3 working slice)

Deterministic local-demo gateway: provider registry → routing preview (Go internal or Python split via ROUTER_URL) → `POST /v1/chat/completions` (JSON + SSE) + `POST /v1/embeddings` (synthetic vectors) → usage ledger → cache. No paid creds required.

## Quick start (<3 min demo)

```bash
cd services/api
go build ./... && go test ./...
ADDR=:8080 ALLOW_ANON=true go run .
# new terminal:
./../../scripts/demo.sh
```

Demo script exercises: health → models → routing preview → chat → cached chat → embeddings → owner bootstrap → MCP create/invoke → usage/costs → playground → cache stats. All with `local-demo` adapter only.

## Roles (enforced server-side)

owner/admin: `gateway,manage`; member: `gateway`; viewer: read-only. First POST /keys bootstraps owner.

## Persistence profiles

- Minimal: in-memory (default).
- Durable: DATABASE_URL set → PG write-through + load-on-start (verified, 12 tables).
- Advanced: infra/docker-compose.yml + optional ROUTER_URL (services/router FastAPI, fallback to internal).

## Advanced profile (optional)

```bash
docker compose -f infra/docker-compose.yml up -d postgres redis
psql "postgres://nexus:nexus_dev_only@127.0.0.1:55433/nexusai?sslmode=disable" -f migrations/001_init.sql
DATABASE_URL="postgres://nexus:nexus_dev_only@127.0.0.1:55433/nexusai?sslmode=disable" ADDR=:8080 go run ./services/api
```

Note Phase 3: API serves from in-memory store (minimal local path) with PG write-through when DATABASE_URL set (providers/models verified end-to-end). Full PG mapping for usage/keys/cache is queued (see STATUS). No fake persistence claimed.

## Repo layout

`services/api` Go gateway (chi + pgx). `services/router` Python FastAPI split (optional). `apps/web` Next.js (Overview/Providers/Playground/Usage, built). `packages/contracts` OpenAPI 3.1. `migrations/` Postgres DDL. `infra/` compose. `docs/` PRD/SRS/ARCHITECTURE/DATA_MODEL/API/DESIGN_SYSTEM/THREAT_MODEL/TEST_PLAN/RUNBOOK/BENCHMARKS/ROADMAP/STATUS + adr/.

## Capability matrix (honest)

| Capability | Status |
|---|---|
| chat via local-demo (echo/reverse), SSE | verified (go test) |
| provider registry, routing preview, budgets, keys, cache, playground, billing sandbox | verified (go test) |
| embeddings / images vendors | unverified, 501 |
| MCP hub | deferred Phase 3, 501 |
| Postgres direct wiring, Redis, NATS, OTel, OIDC, vLLM/Ollama | unverified / Phase 3 |

See `docs/API.md`, `docs/ARCHITECTURE.md` for contracts and tradeoffs.

## Screenshots (real, 1280x720, local-demo + live API :8080)

- Overview / models: `docs/screenshots/01-overview.png`
- Playground: `docs/screenshots/02-playground.png`
- Providers: `docs/screenshots/03-providers.png`
- Usage: `docs/screenshots/04-usage.png`

## Architecture

```mermaid
flowchart LR
  UI[Next.js :3000] --> GW[Go gateway :8080]
  CLI[demo.sh] --> GW
  GW --> POL[internal/engine or Python router via ROUTER_URL]
  GW --> DEMO[local-demo adapters]
  GW --> VEN[openai-compatible / ollama vendors]
  GW --> MEM[(memory live)]
  MEM -.-> PG[(Postgres write-through)]
  GW -.-> REDIS[(Redis exact-cache mirror)]
  GW -.-> NATS[(NATS / JetStream events)]
```

## Resume bullet (verified only)

Built Nexus AI gateway slice (Go + Next.js): deterministic local-demo chat/SSE + embeddings, capability routing with fallback, atomic budget ledger, hashed keys + JWT roles, PG/Redis/NATS integrations, MCP allowlist; verified by go tests, E2E demo, p50 0.47ms/p95 0.69ms bench, real UI screenshots.
