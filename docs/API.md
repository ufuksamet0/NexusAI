# API — Nexus AI

Base `http://localhost:8080`. Management under `/`, OpenAI-compatible under `/v1`. Full YAML: packages/contracts/openapi.yaml.
Envelope: JSON; errors are RFC7807 problem-details `{type,title,status,detail,instance}` + `X-Request-ID`.

| Method/Path | Auth | Codes |
|---|---|---|
| GET /healthz, /readyz | none | 200 |
| GET /providers, POST /providers | POST needs key (bootstrap first) | 200/201/400/401 |
| GET /models | public | 200 |
| POST /v1/chat/completions `{model?,messages[],stream?,policy_id?}` | key if ALLOW_ANON=false | 200 SSE/JSON, 400/404/422/429/503 |
| POST /v1/embeddings, /v1/images/generations | — | 501 unverified |
| POST /routing/preview, GET/POST /routing/policies, DELETE /routing/policies/{id} | mutating needs key | 200/201/204/404/422 |
| GET /usage?limit, GET /costs, GET/POST /budgets | POST needs key | 200/201 |
| POST /keys (reveal once `{id,prefix,api_key}`), GET /keys, DELETE /keys/{id} | bootstrap then key | 201/200/204/401/403 |
| GET /cache/stats, DELETE /cache/entries | DELETE needs key | 200/204 |
| POST /playground/runs, GET /playground/runs | public in Phase 2 | 201/200 |
| GET /billing/statements | public | 200 sandbox |
| POST /mcp/... | — | 501 Phase 3 |
