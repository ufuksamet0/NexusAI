# Demo script — Nexus AI (90 seconds)

Total 90s. Prerequisites: `ADDR=:8080 ALLOW_ANON=true go run ./services/api` running. No paid creds.

| t | Action | Command / screen | Expected |
|---|---|---|---|
| 0–10s | Health + models | `curl /healthz`, `curl /models` — Overview page | `ok`, 3 demo models (echo/reverse/embed) |
| 10–25s | Routing preview | `POST /routing/preview {"policy_id":"pol-default"}` | winner + scored candidates, deterministic tie-break |
| 25–45s | CHALLENGE: chat + SSE | `POST /v1/chat/completions` JSON then `"stream":true` — Playground page | streaming tokens, usage recorded, cached 2nd call |
| 45–60s | Embeddings + playground | `POST /v1/embeddings`, `POST /playground/runs` | synthetic vector, run persisted |
| 60–75s | FAILURE/RECOVERY: kill vendor | register `openai-compatible` with bad base_url → chat → timeout → automatic demo fallback (no partial concat) | 200 via fallback model, audit `router.delegate.fallback` |
| 75–90s | Observability + backup | `GET /metrics`, `GET /usage`, `GET /admin/export` (owner) | counters, cost statement (sandbox), backup JSON |

Lines: `scripts/demo.sh` runs the full flow unattended (DEMO_OK). Evidence: `docs/evidence/demo-2026-11-29.log`, screenshots in `docs/screenshots/`.
