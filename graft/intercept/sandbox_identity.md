# intercept/sandbox_identity.go

- sandboxIdentity · struct · L30-L33 — sandboxIdentity
- sandboxIdentityKey · struct · L35-L35 — sandboxIdentityKey
- sandboxIdentities · struct · L42-L45 — sandboxIdentities
- sandboxIdentitiesKey · struct · L47-L47 — sandboxIdentitiesKey
- WithSandboxIdentities · function · L53-L74 — func WithSandboxIdentities(ctx context.Context, host string, ips []netip.Addr) context.Context
- sandboxIdentitiesFor · function · L79-L99 — func sandboxIdentitiesFor(ctx context.Context, addr string) (host string, ips []netip.Addr, ok bool)
- WithSandboxIdentity · function · L111-L117 — func WithSandboxIdentity(ctx context.Context, host string, ip netip.Addr) context.Context
- sandboxIdentityFor · function · L126-L140 — func sandboxIdentityFor(ctx context.Context, addr string) (host string, ip netip.Addr, ok bool)
