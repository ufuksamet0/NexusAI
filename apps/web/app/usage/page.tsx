"use client";
import { useEffect, useState } from "react";
const base = process.env.NEXT_PUBLIC_API || "http://localhost:8080";
export default function Usage() {
  const [u, setU] = useState<any>(null); const [c, setC] = useState<any>(null);
  useEffect(() => {
    fetch(`${base}/usage?limit=20`).then(r => r.json()).then(setU);
    fetch(`${base}/costs`).then(r => r.json()).then(setC);
  }, []);
  return (<main><h1>Usage</h1><h2>Costs</h2><pre>{JSON.stringify(c, null, 2)}</pre>
    <h2>Events</h2><pre>{JSON.stringify(u, null, 2)}</pre></main>);
}
