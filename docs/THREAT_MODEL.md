# THREAT_MODEL — Nexus AI

Scope: local-demo gateway, no external egress in Phase 2.
STRIDE: spoofing→keys/AdminToken; tampering→policy/budget guarded by key+audit; repudiation→audit_events + X-Request-ID logs (no raw keys/prompts); info disclosure→hash-only storage, one-time reveal; DoS→1MB body cap, 30s ctx timeout, bounded page sizes, TryReserve 429; elevation→bootstrap-once, revoke enforced server-side.
Out of scope (Phase 3): OIDC, mTLS node, SSRF allowlists for real vendors, KMS for provider_credentials. No compliance claimed.
