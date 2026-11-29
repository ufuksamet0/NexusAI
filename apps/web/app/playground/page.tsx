"use client";
import { useState } from "react";
const base = process.env.NEXT_PUBLIC_API || "http://localhost:8080";
export default function Playground() {
  const [prompt, setPrompt] = useState("hello nexus");
  const [out, setOut] = useState<any>(null);
  async function run() {
    const r = await fetch(`${base}/v1/chat/completions`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ messages: [{ role: "user", content: prompt }] }) });
    setOut(await r.json());
  }
  return (<main><h1>Playground</h1>
    <label htmlFor="prompt">Prompt</label>
    <input id="prompt" value={prompt} onChange={e => setPrompt(e.target.value)} style={{ width: 400, display: 'block', margin: '8px 0' }} aria-describedby="hint" />
    <span id="hint">Sent to local-demo gateway; no keys leave the browser demo.</span>
    <div><button onClick={run} aria-live="polite">Run</button></div>
    <pre aria-live="polite" tabIndex={0}>{JSON.stringify(out, null, 2)}</pre>
  </main>);
}
