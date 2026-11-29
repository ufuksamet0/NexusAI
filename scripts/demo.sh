#!/bin/bash
set -euo pipefail
BASE="${BASE_URL:-http://localhost:8080}"
echo "== health =="; curl -sf "$BASE/healthz"; echo
echo "== models =="; curl -sf "$BASE/models"; echo
echo "== routing preview =="; curl -sf -X POST "$BASE/routing/preview" -H 'Content-Type: application/json' -d '{"policy_id":"pol-default"}'; echo
echo "== chat =="; curl -sf -X POST "$BASE/v1/chat/completions" -H 'Content-Type: application/json' -d '{"messages":[{"role":"user","content":"hello nexus"}]}'; echo
echo "== cached chat =="; curl -sf -X POST "$BASE/v1/chat/completions" -H 'Content-Type: application/json' -d '{"messages":[{"role":"user","content":"hello nexus"}]}'; echo
echo "== embeddings =="; curl -sf -X POST "$BASE/v1/embeddings" -H 'Content-Type: application/json' -d '{"model":"demo-embed-1","input":"hello"}'; echo
echo "== bootstrap owner key =="; KEY_JSON=$(curl -sf -X POST "$BASE/keys" -H 'Content-Type: application/json' -d '{"name":"demo-owner"}' || true); echo "$KEY_JSON" | head -c 200; echo
KEY=$(echo "$KEY_JSON" | python3 -c "import sys,json;print(json.load(sys.stdin).get('api_key',''))" 2>/dev/null || true)
if [ -n "${KEY:-}" ]; then
  echo "== mcp create (owner) =="; curl -sf -X POST "$BASE/mcp/servers" -H "X-API-Key: $KEY" -H 'Content-Type: application/json' -d '{"name":"demo","url":"local-demo://tools"}'; echo
fi
echo "== mcp invoke echo =="; curl -sf -X POST "$BASE/mcp/tools/local-demo/invoke" -H 'Content-Type: application/json' -d '{"tool":"echo","args":{"text":"hi"}}'; echo
echo "== usage/costs =="; curl -sf "$BASE/usage?limit=5"; echo; curl -sf "$BASE/costs"; echo
echo "== playground =="; curl -sf -X POST "$BASE/playground/runs" -H 'Content-Type: application/json' -d '{"model":"demo-echo-1","prompt":"compare me"}'; echo
echo "== cache stats =="; curl -sf "$BASE/cache/stats"; echo
echo DEMO_OK
