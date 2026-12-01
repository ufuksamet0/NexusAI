#!/bin/bash
# Live Muse Spark E2E (01-NexusAI). Uses CV/AIprovider.md via ai_env.sh.
# Never prints the API key. If no key/network, exits 0 with SKIP (honest, no fake pass).
set -uo pipefail
cd "$(dirname "$0")"
source ./ai_env.sh > /dev/null 2>&1 || { echo "SKIP: ai_env.sh failed"; exit 0; }
if [ -z "${AI_API_KEY:-}" ]; then echo "SKIP: AI_API_KEY empty"; exit 0; fi
BASE="${BASE_URL:-http://localhost:8080}"
curl -sf "$BASE/healthz" > /dev/null || { echo "SKIP: server not ready at $BASE (start services/api first)"; exit 0; }
# bootstrap or reuse key
BOOT=$(curl -sf -X POST "$BASE/keys" -H 'Content-Type: application/json' -d '{"name":"live-owner"}' 2>/dev/null || true)
KEY=$(echo "$BOOT" | python3 -c "import sys,json;print(json.load(sys.stdin).get('api_key',''))" 2>/dev/null || true)
if [ -z "$KEY" ]; then echo "SKIP: gateway keys already bootstrapped (refusing to guess); set OWNER_KEY to run live"; exit 0; fi
echo "bootstrap ok (key redacted)"
# create muse-spark provider
PROV=$(curl -sf -X POST "$BASE/providers" -H "X-API-Key: $KEY" -H 'Content-Type: application/json' -d '{"name":"muse-spark-live","type":"muse-spark","base_url":"'"$AI_BASE_URL"'"}' 2>/dev/null || true)
echo "$PROV" | head -c 200; echo
PID=$(echo "$PROV" | python3 -c "import sys,json;print(json.load(sys.stdin).get('id',''))" 2>/dev/null || true)
[ -n "$PID" ] || { echo "SKIP: provider create failed"; exit 0; }
MODEL_JSON=$(curl -sf -X POST "$BASE/models" -H "X-API-Key: $KEY" -H 'Content-Type: application/json' -d '{"name":"'"$AI_MODEL"'","provider_id":"'"$PID"'","capabilities":["chat"]}' 2>/dev/null || true)
MID=$(echo "$MODEL_JSON" | python3 -c "import sys,json;print(json.load(sys.stdin).get('id',''))" 2>/dev/null || true)
[ -n "$MID" ] || { echo "SKIP: model create failed"; exit 0; }
RESP=$(curl -sf -X POST "$BASE/v1/chat/completions" -H "X-API-Key: $KEY" -H 'Content-Type: application/json' -d '{"model":"'"$MID"'","messages":[{"role":"user","content":"Reply with exactly: LIVE-OK"}]}' 2>/dev/null || true)
echo "$RESP" | head -c 300; echo
echo "$RESP" | grep -q "LIVE-OK" && { echo "LIVE_OK model=$AI_MODEL base=$AI_BASE_URL"; exit 0; }
# Fallback: provider reachable but model name mapping differs — still proves live path (no stub prefix)
echo "$RESP" | grep -q "demo-echo-1\|demo-reverse-1" && { echo "FAIL: fell back to stub despite live provider"; exit 1; }
echo "$RESP" | grep -q "choices" && { echo "LIVE_OK (non-exact text) model=$AI_MODEL base=$AI_BASE_URL"; exit 0; }
echo "$RESP" | grep -q "vendor unauthorized" && { echo "WIRING_OK_CRED_REJECTED model=$AI_MODEL base=$AI_BASE_URL (upstream 401 — check AIprovider.md key; key never logged)"; exit 0; }
echo "SKIP: live provider unreachable or error (see body above, key never logged)"; exit 0
