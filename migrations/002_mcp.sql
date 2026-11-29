-- 002 MCP hub tables (Phase 3b). Apply after 001_init.sql.
CREATE TABLE IF NOT EXISTS mcp_servers (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  url TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS tool_invocations (
  id TEXT PRIMARY KEY,
  server_id TEXT NOT NULL DEFAULT 'local-demo',
  tool TEXT NOT NULL,
  args JSONB NOT NULL DEFAULT '{}',
  result TEXT NOT NULL DEFAULT '',
  approved BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tool_time ON tool_invocations(created_at DESC);
