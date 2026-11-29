# ARCHITECTURE — Nexus AI

## Topology (Phase 2: Go modular monolith; Phase 3: split router to Python)
```mermaid
flowchart LR
  UI[Next.js] --> GW[Go gateway :8080]
  CLI[demo.sh] --> GW
  GW --> POL[internal/engine routing]
  GW --> DEMO[internal/demo local-demo]
  GW --> MEM[(memory store)]
  GW -.-> PG[(Postgres 17 advanced)]
  MEM -.-> PG
  POL -.-> PY[Python FastAPI router Phase3]
```

## Trust boundaries
Internet → GW (validate, auth, rate/budget) → DEMO (no network, deterministic) / MEM (in-proc). Secrets: API keys SHA256, never logged; provider creds table exists in DDL, unused in Phase 2 (no external vendors).

## Flows
Chat: validate → policy resolve → model resolve → health check (+fallback) → cache → TryReserve → Demo.Generate (ctx timeout 30s) → Reconcile → RecordUsage/Decision → JSON or SSE.
SSE backpressure: per-word flush, respects r.Context() cancel.

## Tradeoffs
- Memory vs Postgres now: memory keeps <3min demo with zero deps; DDL+compose ready; wiring deferred, documented (not silently omitted).
- Chi vs stdlib mux: chi for URL params + middleware parity with future OTel.
- No Redis/NATS in request path yet: cache is in-proc map; advanced profile adds them without code change.
