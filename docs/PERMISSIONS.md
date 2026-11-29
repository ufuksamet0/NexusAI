# Permissions matrix — Nexus AI (enforced server-side, tested)

| Endpoint | owner | admin | member | viewer | anon (ALLOW_ANON) |
|---|---|---|---|---|---|
| GET /healthz /readyz /metrics | y | y | y | y | y |
| GET /providers /models | y | y | y | y | y |
| POST /providers, POST /models | y (manage) | y (manage) | 403 | 403 | 401 |
| POST /v1/chat/completions, /v1/embeddings, /routing/preview | y | y | y (gateway) | 403* | y (demo) |
| GET /usage /costs /cache/stats /billing | y | y | y | y (read) | y |
| POST /routing/policies, /budgets, /keys, DELETE /* | y (manage) | y (manage) | 403 | 403 | 401 |
| POST /mcp/servers | y (manage) | y (manage) | 403 | 403 | 401 |
| POST /mcp/tools/{id}/invoke (echo) | y | y | y | 403 | y |
| POST /mcp/tools/{id}/invoke (time, side-effect) | y + approve | y + approve | y + approve | 403 | approve |
| POST /auth/token | y (manage) | y (manage) | 403 | 403 | 401/501 if JWT_SECRET unset |

*viewer JWT has no scopes; public reads rely on AllowAnon demo mode.
Auth: X-API-Key (hash, revoke) OR Authorization Bearer JWT (HS256, role claim, exp) when JWT_SECRET set. First POST /keys bootstraps owner.
