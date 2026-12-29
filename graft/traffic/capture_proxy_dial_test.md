# traffic/capture_proxy_dial_test.go

- signalHandshakeConn · struct · L21-L25 — signalHandshakeConn
- Write · method · L27-L38 — func (c *signalHandshakeConn) Write(p []byte) (int, error)
- TestHTTPProxyDialerConnectsToPinnedAddress · function · L40-L70 — func TestHTTPProxyDialerConnectsToPinnedAddress(t *testing.T)
- TestHTTPSProxyDialerRejectsUntrustedProxyTLSByDefault · function · L74-L95 — func TestHTTPSProxyDialerRejectsUntrustedProxyTLSByDefault(t *testing.T)
- TestHTTPSProxyDialerCancellationRace · function · L103-L149 — func TestHTTPSProxyDialerCancellationRace(t *testing.T)
- TestRecorderRejectsUntrustedHTTPSUpstreamProxyByDefault · function · L154-L206 — func TestRecorderRejectsUntrustedHTTPSUpstreamProxyByDefault(t *testing.T)
- startSyntheticHTTPSProxy · function · L208-L249 — func startSyntheticHTTPSProxy(t *testing.T, wantAuth string, onConnect func(target, auth string)) *httptest.Server
- TestRecorderAllowsTrustedHTTPSUpstreamProxyAndExplicitOptIn · function · L251-L353 — func TestRecorderAllowsTrustedHTTPSUpstreamProxyAndExplicitOptIn(t *testing.T)
