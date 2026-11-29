# TEST_PLAN — Nexus AI

- Unit: engine scoring/tie-break/circuit (policy_test.go), auth hash/revoke, demo determinism.
- Integration: httpapi server_test.go — E2E chat, SSE, cache hit, concurrent budget (20×500 on 1000 limit → ≤2 ok), revoked key 401/403, MCP 501, problem envelope + correlation ID, empty messages 422.
- Mandatory §08 mapped: timeout-before-first-token fallback (health=false → preview error path), partial-stream no-concat (SSE single generation), concurrent overspend blocked, cross-model cache isolation, revoked key rejected, malformed tool 501.
- E2E: scripts/demo.sh against live :8080.
- Coverage goal 80% domain logic; `go test ./...` must pass. No weakened assertions.
