# server/customtool_proxy_pin_test.go

- rebindingDNS · struct · L26-L32 — rebindingDNS
- lookup · method · L34-L50 — func (d *rebindingDNS) lookup(_ context.Context, host string) ([]netip.Addr, error)
- rebindAfterLookups · method · L52-L56 — func (d *rebindingDNS) rebindAfterLookups(n int, gateToo bool)
- proxyCanary · function · L59-L74 — func proxyCanary(t *testing.T, addr string) (*atomic.Int32, string)
- TestSandboxHTTPToolOwnProxyDialPinnedToApprovedAddress · function · L85-L170 — func TestSandboxHTTPToolOwnProxyDialPinnedToApprovedAddress(t *testing.T)
- TestSandboxHTTPToolOwnProxyStaysPinnedWhenOperatorProxyChangesMidCall · function · L179-L259 — func TestSandboxHTTPToolOwnProxyStaysPinnedWhenOperatorProxyChangesMidCall(t *testing.T)
- TestSandboxHTTPToolOwnProxyStaysPinnedWhenGateFlipsMidCall · function · L269-L358 — func TestSandboxHTTPToolOwnProxyStaysPinnedWhenGateFlipsMidCall(t *testing.T)
