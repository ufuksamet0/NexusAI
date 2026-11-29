# DATA_MODEL — Nexus AI

ER (full DDL in migrations/001_init.sql; memory mirror in store/memory.go):
providers 1—N models, models N—1 providers; routing_policies 1—N routing_decisions; budgets 1—N usage_events (logical); api_keys standalone; cache_entries by (model+prompt); playground_runs by session.

Conventions: TEXT public IDs (`prov_…`, `key_…`), UTC timestamps, immutable usage/decisions/audit, money as micros BIGINT (no float), idempotency_key UNIQUE on requests, indexes on (model_id, created_at) and (policy_id, created_at).
