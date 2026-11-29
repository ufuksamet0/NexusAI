# RTM — Requirements (spec §04/§08 → impl → test → status)

| Req | Impl | Test | Status |
|---|---|---|---|
| Provider registry | httpapi + store + PG write-through | server_test health/models, PG SELECT | verified |
| Gateway chat+SSE | handleChat + demo.Adapter | TestChatEndToEnd/StreamSSE | verified |
| Embeddings demo | handleEmbeddings + demo.Embed | TestEmbeddingsDeterministic | verified (synthetic) |
| Images | 501 | — | unverified |
| Router preview/policies | engine + delegatePreview (ROUTER_URL) | policy_test (4), live preview | verified; Python split verified |
| Ledger reserve/reconcile | TryReserve/Reconcile | TestConcurrentBudgetNoOverspend | verified |
| Keys roles/scopes | auth + handleCreateKey | TestRolesScopes/TestRevokedKeyRejected | verified |
| Cache exact | map[model:prompt] | TestCacheHit | verified |
| Playground | handler + demo | demo.sh | verified |
| Billing sandbox | statements | demo.sh | verified (no real charges) |
| MCP minimal | registry + echo/time allowlist + SSRF guard | TestMCPMalformedRejected + live invoke | verified minimal; full perms Phase 4 |
| Postgres full | DDL 001+002; PG providers/models/policies/usage/decisions/keys/cache/runs/mcp/tools | ephemeral PG e2e 10/10 + restart-load | verified |
| Redis cache | mirror exact-cache, fallback memory | ephemeral redis e2e via:redis | verified optional |
| NATS events | best-effort publish chat/routing | ephemeral nats demo DEMO_OK | verified optional |
| Metrics/obs | /metrics + latency logs + trace headers | live /metrics + traceparent | verified; OTel export queued |
| Vendors | openai-compatible + ollama adapters, POST /models, base_url | stub 200/401/timeout + live stub chat + fallback test | verified vs stub; paid vendors unverified |
| JWT/OIDC-light | HS256 issue/validate + scopes + /auth/token | jwt unit + live member-403 | verified; OIDC discovery queued |
| Rate limit | token bucket per key/IP (429+Retry-After) | TestRateLimit429 | verified (single-replica) |
| Security headers | nosniff/DENY/CSP/etc + trace IDs | TestSecurityHeaders | verified |
| Backup/restore | /admin/export+import, pg_dump | TestExportImportRoundtrip + live 1960B + PG 18KB | verified |
| Bench | bench.sh N=50 | p50 0.44ms p95 0.67ms | measured, single host |
