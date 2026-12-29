# sandbox/upstream.go

- upstreamProxyError · function · L50-L52 — func upstreamProxyError(what string) error
- upstreamProxy · struct · L57-L64 — upstreamProxy
- ParseUpstreamProxy · function · L68-L87 — func ParseUpstreamProxy(raw string) (*url.URL, error)
- upstreamProxyAddr · function · L91-L93 — func upstreamProxyAddr(addr netip.Addr) bool
- UseUpstreamProxy · method · L100-L130 — func (p *EgressPolicy) UseUpstreamProxy(ctx context.Context, raw string) error
- dial · method · L134-L178 — func (u *upstreamProxy) dial(ctx context.Context, _, addr string) (net.Conn, error)
- connect · method · L182-L208 — func (u *upstreamProxy) connect(conn net.Conn, target netip.AddrPort) (net.Conn, error)
- socks5 · method · L212-L291 — func (u *upstreamProxy) socks5(conn net.Conn, target netip.AddrPort) error
