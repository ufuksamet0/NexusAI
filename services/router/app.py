from fastapi import FastAPI
from pydantic import BaseModel
from typing import List, Optional

app = FastAPI(title="NexusAI Router (Python)", version="0.3.0")

class Model(BaseModel):
    id: str
    provider_id: str
    enabled: bool = True
    healthy: bool = True
    capabilities: List[str] = ["chat"]
    price_out: int = 0
    latency_p50_ms: int = 5
    quality: float = 0.5

class PreviewIn(BaseModel):
    policy_prefer: str = "balanced"
    require_caps: List[str] = ["chat"]
    max_price_out: int = 0
    models: List[Model] = []

def score(m: Model, prefer: str) -> float:
    lat = 1.0 / (1.0 + m.latency_p50_ms)
    price = 1.0 / (1.0 + m.price_out / 1000.0)
    if prefer == "cheapest":
        return price * 0.7 + m.quality * 0.2 + lat * 0.1
    if prefer == "fastest":
        return lat * 0.7 + m.quality * 0.2 + price * 0.1
    return m.quality * 0.5 + lat * 0.25 + price * 0.25

@app.get("/health")
def health():
    return {"status": "ok", "service": "router"}

@app.post("/routing/preview")
def preview(body: PreviewIn):
    cands = []
    for m in body.models:
        if not m.enabled or not m.healthy:
            continue
        if any(c not in m.capabilities for c in body.require_caps):
            continue
        if body.max_price_out and m.price_out > body.max_price_out:
            continue
        cands.append({"model_id": m.id, "score": score(m, body.policy_prefer)})
    cands.sort(key=lambda c: (-c["score"], c["model_id"]))
    if not cands:
        return {"winner": None, "candidates": [], "error": "no eligible models"}
    return {"winner": cands[0]["model_id"], "candidates": cands}
