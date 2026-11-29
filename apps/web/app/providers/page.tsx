"use client";
import { useEffect, useState } from "react";
const base = process.env.NEXT_PUBLIC_API || "http://localhost:8080";
export default function Providers() {
  const [data, setData] = useState<any>(null);
  const [name, setName] = useState("my-provider");
  useEffect(() => { fetch(`${base}/providers`).then(r => r.json()).then(setData); }, []);
  return (<main><h1>Providers</h1>
    <pre>{JSON.stringify(data, null, 2)}</pre>
    <p>Note: creation requires owner/admin X-API-Key (manage scope). Bootstrap first key via POST /keys.</p>
  </main>);
}
