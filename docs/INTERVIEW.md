# Interview Q bank — Nexus AI

1. Routing: how do filter→score→deterministic-tiebreak + circuit breaker interact? (engine/policy.go; Preview skips disabled/unhealthy, scores latency/quality/price by prefer mode, tie-breaks on model ID.)
2. Budget safety under concurrency? (TryReserve atomic under mutex; 20×500 on 1000-limit test allows ≤2; reconcile after actual.)
3. Timeout before first token? (vendor timeout → eligible fallback via engine.Preview; never concatenates partial streams — single generation only.)
4. Tenant isolation? (cache key = model:prompt; cross-model keys never hit; keys hashed, revoke enforced server-side.)
5. Secrets handling? (provider creds env-only, never logged; API keys SHA256 + reveal-once; JWT HS256 local.)
6. Why memory-first + PG write-through? (zero-dep <3min demo; PG durable copy, idempotent resync, restart-load verified 10/10 tables.)
7. SSE backpressure/cancel? (per-word flush, respects r.Context; client disconnect stops generation.)
8. MCP safety? (allowlist echo/time, schema validation, approve flag for side effects, SSRF URL guard, 422/403/404 mapping.)
