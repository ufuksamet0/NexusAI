'use client';
import { useEffect, useRef, useState } from 'react';
import { API_BASE,apiFetch,request } from '../_product/client';
export default function Playground(){
 const [prompt,setPrompt]=useState(''),[answer,setAnswer]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[models,setModels]=useState<any[]>([]),[model,setModel]=useState('');
 const controller=useRef<AbortController|null>(null);
 useEffect(()=>{request('/models').then(r=>setModels(r.data||[])).catch(()=>{});return()=>controller.current?.abort();},[]);
 async function run(){setBusy(true);setAnswer('');setError('');controller.current=new AbortController();
  try{const r=await apiFetch(API_BASE+'/v1/chat/completions',{method:'POST',signal:controller.current.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({model:model||undefined,messages:[{role:'user',content:prompt}]})});const data=await r.json();if(!r.ok)throw new Error(data.detail||'Request failed');setAnswer(data.choices?.[0]?.message?.content||'The provider returned no text.');}
  catch(e){setError(e instanceof Error?e.name==='AbortError'?'Request cancelled.':e.message:'Request failed');}finally{setBusy(false);}
 }
 return <section><h1>Playground</h1><p>Send a request through your configured providers and routing policy.</p><form className="product-form" onSubmit={e=>{e.preventDefault();void run();}}><label>Model<select value={model} onChange={e=>setModel(e.target.value)}><option value="">Automatic routing</option>{models.filter(m=>m.capabilities?.includes('chat')).map(m=><option key={m.id} value={m.id}>{m.name}</option>)}</select></label><label>Message<textarea maxLength={12000} required value={prompt} onChange={e=>setPrompt(e.target.value)}/></label><div className="actions"><button disabled={busy||!prompt.trim()}>{busy?'Generating…':'Send message'}</button>{busy&&<button type="button" onClick={()=>controller.current?.abort()}>Cancel</button>}</div></form>{error&&<p role="alert">{error}</p>}{answer&&<article><h2>Response</h2><p className="product-result">{answer}</p></article>}</section>;
}
