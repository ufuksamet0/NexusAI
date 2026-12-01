"use client";
import AccessBar from "./_product/AccessBar";
import "./_product/product.css";
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body style={{ fontFamily: 'Inter,system-ui', margin: 0, background: '#F8FAFC', color: '#0F172A' }}>
        <a href="#main">Skip to content</a>
        <nav aria-label="Primary" style={{ padding: 12, borderBottom: '1px solid #E2E8F0', display: 'flex', gap: 16 }}>
          <b aria-label="Nexus AI home">Nexus AI</b>
          <a href="/">Overview</a><a href="/providers">Providers</a>
          <a href="/playground">Playground</a><a href="/usage">Usage</a>
        </nav>
        <div id="main" style={{ padding: 24, maxWidth: 960 }}><AccessBar />{children}</div>
      </body>
    </html>
  );
}
