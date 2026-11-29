export default async function Page() {
  const base = process.env.NEXT_PUBLIC_API || 'http://localhost:8080';
  let models: any = null;
  try {
    const r = await fetch(`${base}/models`, { cache: 'no-store' });
    models = await r.json();
  } catch { models = { error: 'api offline — start services/api on :8080' }; }
  return (
    <main style={{ fontFamily: 'Inter,system-ui', padding: 24, maxWidth: 900 }}>
      <h1>Nexus AI — Overview</h1>
      <p>Universal gateway (working slice, local-demo + optional vendors).</p>
      <h2>Models</h2>
      <pre>{JSON.stringify(models, null, 2)}</pre>
      <p>Playground and Providers call the same REST API as scripts/demo.sh.</p>
    </main>
  );
}
