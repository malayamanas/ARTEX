# server/sharedbrowser_cdp_proxy_test.go

- proxyTestEndpoint · function · L16-L28 — func proxyTestEndpoint(t *testing.T) (*sharedBrowser, string, func())
- openProxyWS · function · L30-L41 — func openProxyWS(t *testing.T, ep string, headers http.Header) *websocket.Conn
- TestSharedBrowserCDPOrigin · function · L43-L58 — func TestSharedBrowserCDPOrigin(t *testing.T)
- requireProxyClosed · function · L60-L66 — func requireProxyClosed(t *testing.T, ws *websocket.Conn)
- TestSharedBrowserCDPDisconnect · function · L68-L97 — func TestSharedBrowserCDPDisconnect(t *testing.T)
- TestSharedBrowserCDPEventAuthorization · function · L99-L163 — func TestSharedBrowserCDPEventAuthorization(t *testing.T)
- TestSharedBrowserCDPConcurrentShutdown · function · L165-L175 — func TestSharedBrowserCDPConcurrentShutdown(t *testing.T)
