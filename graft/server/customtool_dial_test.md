# server/customtool_dial_test.go

- routeDialer · struct · L27-L31 — routeDialer
- newRouteDialer · function · L33-L37 — func newRouteDialer(g *gateServer) *routeDialer
- route · method · L39-L43 — func (d *routeDialer) route(addr, to string)
- dial · method · L45-L54 — func (d *routeDialer) dial(ctx context.Context, network, addr string) (net.Conn, error)
- calls · method · L56-L60 — func (d *routeDialer) calls() []string
- set · method · L62-L66 — func (r *countingResolver) set(host string, ips ...string)
- approveTarget · function · L69-L81 — func approveTarget(t *testing.T, g *gateServer, task *Task, tool interface { Name() string }, call func() (string, bool), key string)
- TestCustomHTTPDirectDialPinned · function · L86-L116 — func TestCustomHTTPDirectDialPinned(t *testing.T)
- TestCustomHTTPGateOffTransportUnchanged · function · L123-L153 — func TestCustomHTTPGateOffTransportUnchanged(t *testing.T)
- TestHTTPProxyTransportProxyScheme · function · L157-L178 — func TestHTTPProxyTransportProxyScheme(t *testing.T)
- passRoundTripper · struct · L182-L182 — passRoundTripper
- RoundTrip · method · L184-L186 — func (p passRoundTripper) RoundTrip(r *http.Request) (*http.Response, error)
- TestHTTPToolTransportDefaultTransportNotStd · function · L190-L200 — func TestHTTPToolTransportDefaultTransportNotStd(t *testing.T)
- TestCustomHTTPRedirectHopDialPinned · function · L204-L233 — func TestCustomHTTPRedirectHopDialPinned(t *testing.T)
- TestCustomToolTestEndpointDialUngated · function · L237-L255 — func TestCustomToolTestEndpointDialUngated(t *testing.T)
- TestCustomHTTPOwnProxyGated · function · L263-L326 — func TestCustomHTTPOwnProxyGated(t *testing.T)
- TestTargetGateEndToEndDialRebindBlocked · function · L333-L388 — func TestTargetGateEndToEndDialRebindBlocked(t *testing.T)
