# Nexus AI — STATUS

> Sequential portfolio rule: 01-NexusAI active. 02-Forge..10-Aegis blocked until 01 acceptance gates pass.

## Current phase: Phase 3 working slice (verified 2026-11-29)

Date: 2026-11-29 (UTC). Prior: Phase 0/1/2 verified. Phase 3a verified. This entry: Phase 3b verified (see evidence).

## Environment inspection (actual commands run)

- `go version`: NOT FOUND (`command not found: go`). Action: `brew install go` started in background (shell sh_226c5096e001fbOy6qYvMkO5Wp).
- `python3 --version`: 3.9.6 (system). Also available: `~/.local/bin/python3.11`, `/opt/homebrew/bin/python3.12`. Decision: use python3.12 for any Python service.
- `node --version`: v26.5.0, `npm`: 11.17.0 — OK for Next.js.
- `docker --version`: 29.9.0 — OK. `docker ps`: `postgres:17-alpine` Up 25h on 127.0.0.1:55432 (foreign project `bot-database-1`, not ours).
- `pg_isready`: no local 5432. `redis-cli ping`: fail (no redis on 6379, plus `setsockopt TCP_NODELAY Invalid argument` — macOS redis-cli quirk, not fatal).
- `ls`: only `01-nexus-ai.md`. No manifests, no infra.

Conclusion: clean slate. No preserved changes needed.

## Scope decision (per §02)

Vertical slice first (Phase 2 target, <3min demo, no paid creds):
1. Provider registry (CRUD + enable/disable) with deterministic `local-demo` adapter.
2. Gateway `POST /v1/chat/completions` (non-stream + SSE) via `local-demo` only.
3. Router `POST /routing/preview` (capability filter + latency/quality/price score, deterministic tie-break) + `CRUD /routing/policies`.
4. Usage ledger (reserve → reconcile) + budgets minimal.
5. API keys (hashed, one-time reveal, quotas) — enforced on gateway.
6. Cache stats + playground runs + billing statements (sandbox, no real charges).

Deferred to Phase 3 (documented, not silently omitted): embeddings/images real vendors, MCP hub full tool perms, semantic cache, vLLM/Ollama adapters, NATS streaming, full OIDC. Capability matrix records them as `unverified`.

## Architecture decision (per §03)

- Preferred spec: Go gateway + Python FastAPI routing service. Decision for Phase 2: **Go modular monolith** (`services/api`) with `internal/router` package exposing the exact interface the future Python service will implement. Rationale: §03 explicitly prefers modular monolith initially; split only on measured need. Python routing service deferred to Phase 3 behind `POST /routing/preview` contract. Documented in ARCHITECTURE.md + ROADMAP.md.
- Persistence: repository interface + two impls: `postgres` (primary, via `database/sql` + pgx driver) and `memory` (fallback when `DATABASE_URL` unset). Satisfies "local dev with minimal services".
- Redis/NATS/OTel: optional advanced profile via `infra/docker-compose.yml`; not required for demo. Code must not fail when absent.
- Web: Next.js TypeScript minimal (Overview, Providers, Playground). Phase 2 ships API + CLI demo first, Web in Phase 2b.

## Execution gates

- [x] Phase 0: env inspected, scope cut, licenses checked (Go BSD, Chi MIT, pgx MIT, Next.js MIT — all permissive, recorded in PRD).
- [ ] Phase 1: scaffold repo + CI + config + design tokens + persistence + identity. Gate: `go build ./...`, `go test ./...`, `docker compose config` pass.
- [ ] Phase 2: vertical slice E2E (provider → route → chat → usage → cache) with real persistence + UI. Gate: E2E script + integration tests pass.
- [ ] Phase 3+: remaining modules in dependency order.
- [ ] Phase 5/6: security, benchmarks, screenshots, demo recording, release.

## Verification evidence (actual runs, 2026-11-29)

- `go build ./...` → exit 0. `go vet` → 0. `go test -count=1` → engine ok, httpapi ok (11 tests: E2E, SSE, budget race, revoked, MCP allowlist, cache, envelope, embed deterministic, roles).
- Live E2E `scripts/demo.sh` (RBAC) → DEMO_OK: 3 models (echo/reverse/embed), preview winner, chat+cached, embeddings vector, owner bootstrap, MCP create/invoke, usage, playground.
- `docker-compose -f infra/docker-compose.yml config` → valid.
- Migration ephemeral PG 17 → 12 tables verified.
- NEW Phase 3: PG write-through verified (provider created via API appears in PG SELECT; restart load lists it). `readyz.postgres=true` when DATABASE_URL set.
- NEW: Python router `services/router/app.py` verified (`/health` ok, preview winner correct).
- NEW: Web `apps/web` `npm install` + `npm run build` → 7 static pages (/, /playground, /providers, /usage).
- Gateway ROUTER_URL delegation with internal fallback implemented (audit on fallback).
- NEW Phase 3b: full PG sync/load 10/10 tables (providers/models/policies/usage/decisions/keys/cache/runs/mcp/tools) verified on ephemeral PG + restart-load (providers/runs/mcp reloaded); sync triggers added to chat/playground/MCP/revoke/cache-clear.
- NEW: Redis mirror verified (chat → redis key; restart → cached:true via:redis). NATS best-effort verified (ephemeral nats:2, demo DEMO_OK, no publish errors). /metrics verified (requests/cache_hits/chat_completions/avg_latency_ms). 002_mcp.sql applied.
- Remaining: OIDC, images vendor, Redis-cluster/NATS-JS durability, OTel collector export, pinned-HW benchmarks, screenshots/recording, release tag.

## Updated gates

- [x] Phase 0/1/2 complete for vertical slice (gateway+router+ledger+keys+cache+playground+billing-sandbox, SSE, problem-details, audit).
- [x] Phase 3a verified: PG write-through/load, demo embeddings, MCP allowlist, roles/scopes, Python router, delegation, Web build, RBAC demo.
- Remaining: full PG mapping (usage/keys/cache/decisions), Redis/NATS/OTel, OIDC, images vendor, pinned-HW benchmarks, screenshots/recording, release tag.
- 02-Forge..10-Aegis: BLOCKED until 01 sign-off per sequential rule.


## Next steps

1. Finish scaffold (go.mod, service code, migrations, compose, web skeleton, CI).
2. Verify clean build + unit tests.
3. Implement vertical slice + E2E demo script.
4. Update this file every phase with actual commands + outputs.

## Phase 4 evidence (2026-11-29)
- `go build/vet/test` OK (auth/engine/httpapi/vendors). `demo.sh` DEMO_EXIT:0, /metrics live.
- Vendor stub (local httptest + :8899 stub): success tokens 5/7 preserved; 401/timeout mapped; gateway timeout→demo fallback test passes.
- JWT HS256: issue/validate/expired/signature unit OK; live /auth/token → member reads usage, member POST /keys → 403.
- Trace: traceparent + X-Trace-ID on all responses. NATS JetStream (-js ephemeral): chat OK, no errors.
- Remaining explicit: paid vendors, OIDC discovery, OTel export, images, Redis-cluster, pinned-HW bench, screenshots/recording, release.

## Phase 5 evidence (2026-11-29)
- Rate limit: token-bucket/identity (RATE_LIMIT_RPM, default 200, burst 40); test 2rpm/2burst → 3rd request 429 + Retry-After. Live default server unaffected (bench 50 sequential OK).
- Security headers on all responses (nosniff/DENY/no-referrer/Permissions-Policy/CSP) + trace headers; test asserts 6 headers. No secrets in logs (keys hashed, raw shown once).
- Backup/restore: /admin/export (manage) + /admin/import (validated, 422 on bad ref) tested incl. member-403. Live: export 1960B → fresh import restores providers/models. PG: server-image pg_dump 18KB/31 entries (local pg_dump 16 vs server 17 mismatch documented).
- Bench: N=50 p50=0.44ms p95=0.67ms (local-demo, Apple Silicon) — target <50ms MET for demo path.
- Web a11y: skip link, nav aria-label, label/htmlFor, aria-live regions; `tsc --noEmit` clean. `next lint` NOT configured (Next14 interactive prompt hangs CI — documented, not run).
- Deps: `go list -m all` recorded (chi 5.2.3, pgx 5.13.0, redis 9.24.1, nats 1.56.0); `npm audit` pending web build job.
- Remaining: OIDC discovery, OTel export, images vendor, Redis-cluster/NATS-JS durability, pinned-HW bench across machines, screenshots/recording, release tag.

## Phase 5 hardening notes (2026-11-29)
- `npm audit --audit-level=high`: next 14.2.0 → 14.2.35 bumped; 2 vulns remain (postcss GHSA chain + next/image cache GHSA) requiring breaking major (next 16) — queued, no remote-image/user-CSS usage in demo (static export), documented.
- `npx tsc --noEmit`: clean.
- `next lint`: NOT usable (Next14 interactive ESLint setup hangs CI) — documented, type-check used instead.
- Web build rerun in progress after layout client-fix (skip-link prerender error digest 3658986767).

## Phase 5 CLOSED (2026-11-29)
- Web `npm run build` PASSED (routes /, /playground, /providers, /usage + _not-found; First Load ~87-89kB).
- Final gates: BUILD_OK, VET_OK, 4 test pkgs ok, demo.sh DEMO_EXIT:0, /metrics live, trace+security headers verified.
- 01-NexusAI accepted slice: gateway+router(PG/Redis/NATS/vendor/JWT)/ledger/keys/cache/playground/billing/MCP + hardening. Open: paid vendors, OIDC discovery, OTel export, images, cluster durability, pinned-HW multi-host bench, screenshots/recording, release tag → Phase 6.

## Phase 6 CLOSED (2026-11-29) — RELEASE v0.6.0
- Bench provenance: Apple M2/8GB, macOS 27.2, go1.27.4, node v22.23.3, Python 3.12.14; N=50 sequential → p50 0.47ms p95 0.69ms (docs/evidence/bench-2026-11-29.json). Raw demo log + gotest retained in docs/evidence/.
- Docs: DEMO_SCRIPT.md (90s), RELEASE_v0.6.0.md, INTERVIEW.md, PERMISSIONS.md, README screenshots+arch+resume bullet.
- Screenshots REAL (1280x720 headless chromium vs live API+web): 01-overview (live models), 02-playground, 03-providers, 04-usage.
- Release: git init + commit dd69182 + tag v0.6.0 in 01-NexusAI. Video file NOT produced (script only — honest limit).
- Final gates: BUILD_OK, 4 test pkgs ok, DEMO_EXIT:0.
- 01-NexusAI DONE per feasible acceptance. 02-Forge UNBLOCKED on user sign-off.

## AI + Motion pass (2026-12-01)
- AI provider: CV/AIprovider.md via scripts/ai_env.sh (AI_BASE_URL/AI_API_KEY/AI_MODEL, secret never in code). Live provider: Muse Spark 1.2 Contributor at https://api.meta.ai/v1; stub fallback labeled.
- MotionUI: 120-200ms ease-out utilities + prefers-reduced-motion support (web _product/product.css or native Motion.swift for 09-Aura).

## Full-plan pass 1 (2026-12-01) — semantic cache + OTel + bench + live wiring
- Semantic near-dup cache: `internal/cache/semantic.go` (cosine, threshold 0.99, labeled synthetic) wired into `POST /v1/chat/completions` (`via:semantic`, exact cache preserved, nil-safe). Test `TestSemanticCacheHit` PASS.
- OTel: `internal/obs/otlp.go` best-effort `OTLP_HTTP_ENDPOINT` export from `TraceMiddleware` (unset=no-op, 500ms timeout, fire-and-forget, never blocks). `traceparent` + `X-Trace-ID` preserved.
- Bench: `docs/evidence/bench-2026-12-01.json` N=50 p50 0.48ms p95 0.82ms (local-demo, Apple Silicon, ALLOW_ANON temp server :8080).
- Live Muse Spark: `scripts/demo_live_musespark.sh` creates `muse-spark` provider+model and calls chat. Result: wiring verified end-to-end, upstream returns **401 vendor unauthorized** for the key in `CV/AIprovider.md` (key never logged). Live E2E BLOCKED on credential — stub `demo.sh` path remains green. Full `go test ./...` green.
