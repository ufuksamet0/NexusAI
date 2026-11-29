# PRD — Nexus AI

Mission: universal AI gateway + routing. Users: technical evaluators, early adopters.
Primary demo (<3min, no paid creds): list models → routing preview → chat → cached chat → usage.

Functional (Phase 2 verified): providers CRUD, models list, chat JSON+SSE via local-demo, routing preview + policy CRUD, usage/costs/budgets, keys (hash+reveal-once+revoke), cache stats/clear, playground runs, billing sandbox statement.
Deferred (501, Phase 3): embeddings/images vendors, MCP hub, semantic cache, Python routing split, OIDC, NATS, OTel.

Non-goals: pooled VRAM claims, production SLO, legal compliance claims.
Licenses: Go BSD-3, chi MIT, Next.js MIT, Postgres PostgreSQL Licence — all permissive.
