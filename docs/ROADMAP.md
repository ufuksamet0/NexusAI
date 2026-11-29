# ROADMAP — Nexus AI

- [x] Phase 0 inspect + scope (2026-11-29).
- [x] Phase 1 scaffold + CI + memory + design tokens.
- [x] Phase 2 vertical slice E2E + demo.sh + docs.
- [x] Phase 3a (2026-11-29): PG write-through/load, demo embeddings, MCP allowlist, roles/scopes, Python router + delegation, Web build, RBAC demo.
- [x] Phase 3b (2026-11-29): full PG mapping (providers/models/policies/usage/decisions/keys/cache/runs/mcp/tools = 10/10 verified + restart-load), Redis mirror (via:redis after restart), NATS best-effort (demo DEMO_OK, no errors), /metrics + latency logs, 002_mcp migration, sync on all mutations.
- [x] Phase 4 (2026-11-29): vendor adapters (openai-compatible stub-verified + ollama), POST /models + base_url, JWT HS256 + /auth/token, trace headers, JetStream w/ fallback, PERMISSIONS.md. OIDC discovery, OTel export, images vendor queued.
- [x] Phase 5 (2026-11-29): rate limit, sec headers, export/import+backup, bench p50/p95, PG dump/restore, web a11y+build, tsc clean, audit recorded.
- [x] Phase 6 (2026-11-29): bench+provenance, real screenshots, 90s script, RELEASE v0.6.0 (commit+tag). Video file queued (manual capture).
- [x] Portfolio: INTERVIEW.md, resume bullet (README), demo dataset (demo.sh + evidence). Case study queued (needs multi-host bench).
