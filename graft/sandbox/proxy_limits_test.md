# sandbox/proxy_limits_test.go

- limitedProxy · function · L20-L52 — func limitedProxy(t *testing.T, tunnels int, idle time.Duration) (p *EgressProxy, httpAddr, socksAddr, echo, logPath string)
- dialT · function · L54-L63 — func dialT(t *testing.T, addr string) net.Conn
- connect · function · L65-L75 — func connect(t *testing.T, proxy, target string) (net.Conn, *bufio.Reader, *http.Response)
- socksConnect · function · L77-L89 — func socksConnect(t *testing.T, proxy, target string) (net.Conn, byte)
- echoes · function · L91-L100 — func echoes(t *testing.T, c net.Conn, r io.Reader)
- waitOpen · function · L102-L109 — func waitOpen(t *testing.T, p *EgressProxy, want int)
- TestTunnelLimit · function · L111-L145 — func TestTunnelLimit(t *testing.T)
- TestTunnelSlotsAreNotLeaked · function · L148-L166 — func TestTunnelSlotsAreNotLeaked(t *testing.T)
- TestTunnelIdleTimeout · function · L168-L185 — func TestTunnelIdleTimeout(t *testing.T)
- TestTunnelIdleOneDirection · function · L188-L235 — func TestTunnelIdleOneDirection(t *testing.T)
- TestTunnelIdleDeafTarget · function · L238-L253 — func TestTunnelIdleDeafTarget(t *testing.T)
- TestEgressProxyDefaults · function · L255-L260 — func TestEgressProxyDefaults(t *testing.T)
- TestEgressProxyRefusesTrace · function · L262-L295 — func TestEgressProxyRefusesTrace(t *testing.T)
- TestADBFilteredTunnelIdleTimeout · function · L300-L399 — func TestADBFilteredTunnelIdleTimeout(t *testing.T)
