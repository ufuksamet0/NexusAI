# SRS — Nexus AI (Phase 2 slice)

Traceable requirements:
- REQ-GW-01 chat JSON+SSE, cancellation, backpressure, upstream semantics preserved.
- REQ-RT-01 filter caps/price/health, score latency/quality/price, deterministic tie-break (model ID).
- REQ-RT-02 circuit breaker: unhealthy provider skipped; timeout-before-first-token falls back.
- REQ-LD-01 reserve-before-dispatch atomic; concurrent reservations cannot overspend; reconcile actual.
- REQ-AU-01 keys hashed (SHA256), reveal once, revoke blocks; bootstrap first key.
- REQ-CA-01 tenant-scoped exact cache; cross-model keys isolated.
- REQ-OB-01 problem-details + X-Request-ID on all errors; 400/401/403/404/422/429/501/503 distinguished.
- REQ-SEC-01 no secrets in logs; 1MB body cap on chat; audit events for privileged ops.
