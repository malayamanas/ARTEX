# agent/webfetch_dialer_test.go

- tableResolver · struct · L28-L32 — tableResolver
- newTableResolver · function · L34-L34 — func newTableResolver() *tableResolver
- Name · method · L36-L36 — func (r *tableResolver) Name() string
- LookupIPs · method · L38-L50 — func (r *tableResolver) LookupIPs(_ context.Context, host string) ([]netip.Addr, error)
- set · method · L52-L56 — func (r *tableResolver) set(host string, ips ...string)
- lookups · method · L58-L62 — func (r *tableResolver) lookups() int
- testDialer · struct · L67-L71 — testDialer
- newTestDialer · function · L73-L73 — func newTestDialer() *testDialer
- route · method · L75-L79 — func (d *testDialer) route(addr, to string)
- dial · method · L81-L93 — func (d *testDialer) dial(ctx context.Context, network, addr string) (net.Conn, error)
- calls · method · L95-L99 — func (d *testDialer) calls() []string
- dialFixture · function · L103-L110 — func dialFixture(t *testing.T, d *db.DB, taskID string) (intercept.TargetScope, *tableResolver, *testDialer)
- listener · function · L113-L125 — func listener(t *testing.T, body string) (addr, port string, hits *atomic.Int64)
- runAgentKind · function · L128-L161 — func runAgentKind(t *testing.T, kind string, f hookReachFixture, ctx context.Context, rawURL string)
- TestWebFetchDialerWiredOnEveryAgentKind · function · L166-L195 — func TestWebFetchDialerWiredOnEveryAgentKind(t *testing.T)
- TestWebFetchProxiedDialIsTheProxy · function · L200-L223 — func TestWebFetchProxiedDialIsTheProxy(t *testing.T)
- TestWebFetchRetryAfterLiveSwitchIsPinned · function · L229-L280 — func TestWebFetchRetryAfterLiveSwitchIsPinned(t *testing.T)
