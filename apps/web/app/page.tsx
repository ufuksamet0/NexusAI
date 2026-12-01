'use client';
import { useEffect,useState } from 'react';
import { request,accessKey } from './_product/client';
export default function Page(){
 const [models,setModels]=useState<any[]>([]),[error,setError]=useState(''),[loading,setLoading]=useState(true);
 useEffect(()=>{if(!accessKey()){setLoading(false);return;}request('/models').then(r=>setModels(r.data||[])).catch(e=>setError(e.message)).finally(()=>setLoading(false));},[]);
 return <section><h1>Nexus AI</h1><p>Manage AI providers, route requests and inspect usage from one workspace.</p><p><a href="/providers">Manage providers</a> · <a href="/playground">Open playground</a> · <a href="/usage">View usage</a></p>{error&&<p role="alert">{error}</p>}<h2>Available models</h2>{loading?<p role="status">Loading models…</p>:models.length===0?<p>Connect to the workspace above, then configure a provider to get started.</p>:<table><thead><tr><th>Name</th><th>Provider</th><th>Capabilities</th></tr></thead><tbody>{models.map(m=><tr key={m.id}><td>{m.name}</td><td>{m.provider_id}</td><td>{m.capabilities?.join(', ')}</td></tr>)}</tbody></table>}</section>;
}
