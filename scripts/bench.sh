#!/bin/bash
# Reproducible gateway bench (local-demo, no paid creds). Python timing (macOS-safe).
set -uo pipefail
BASE="${BASE_URL:-http://localhost:8080}"
N="${N:-50}"
OUT="${OUT:-/tmp/nexusai-bench.json}"
curl -sf "$BASE/healthz" > /dev/null || { echo "server not ready at $BASE"; exit 1; }
BASE_URL="$BASE" N="$N" OUT="$OUT" python3 - <<'PY'
import json, os, time, urllib.request
base = os.environ["BASE_URL"]; n = int(os.environ["N"])
body = json.dumps({"messages": [{"role": "user", "content": "bench ping"}]}).encode()
ts = []
for _ in range(n):
    req = urllib.request.Request(base + "/v1/chat/completions", data=body, headers={"Content-Type": "application/json"})
    s = time.perf_counter()
    with urllib.request.urlopen(req, timeout=30) as r:
        r.read()
    ts.append((time.perf_counter() - s) * 1000)
ts.sort()
def pct(p):
    import math
    k = max(0, min(len(ts) - 1, math.ceil(p / 100 * len(ts)) - 1))
    return round(ts[k], 2)
out = {"n": len(ts), "min_ms": round(ts[0], 2), "p50_ms": pct(50), "p95_ms": pct(95), "p99_ms": pct(99), "max_ms": round(ts[-1], 2)}
json.dump(out, open(os.environ["OUT"], "w"), indent=2)
print(json.dumps(out))
PY
echo "summary: $OUT"
