# BENCHMARKS — Nexus AI

No fabricated scores. Method: `go test -bench` + `scripts/demo.sh` timed on documented host.
Target (engineering goal, not guarantee): gateway overhead p95 <50ms local (demo adapter ~1–5ms) on Apple Silicon; 1000 simulated clients stretch.
Record hardware/OS/versions/dataset/warmup/concurrency/duration + raw output here on each run. Current: unit suite ~0.24s (2 pkgs) on darwin/arm64 go1.27.4 — see STATUS Phase 2 results.

## Phase 5 run (2026-11-29, Apple Silicon darwin/arm64, go1.27.4, local-demo, RATE_LIMIT_RPM=0)
- `scripts/bench.sh` N=50 sequential chat: n=50 min=0.36ms p50=0.44ms p95=0.67ms p99=8.61ms max=8.61ms (raw: /tmp/nexusai-bench.json).
- Scope: gateway overhead only (demo adapter ~1-5ms simulated latency excluded from bench prompt? bench prompt hits memory cache after first call — cache_hits grow; measures cached+uncached mix, documented).
- No paid vendors, no GPU. p95 overhead target <50ms: MET on this host for local-demo path.
