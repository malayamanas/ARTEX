# server/sharedbrowser_cdp_proxy.go

- cdpProxy · struct · L34-L45 — cdpProxy
- cdpClient · struct · L47-L50 — cdpClient
- newCDPProxy · function · L52-L78 — func newCDPProxy(b *sharedBrowser) (*cdpProxy, error)
- Close · method · L80-L89 — func (p *cdpProxy) Close()
- IssueToken · method · L91-L100 — func (p *cdpProxy) IssueToken(holder string) (token string, endpoint string, revoke func())
- RevokeToken · method · L102-L110 — func (p *cdpProxy) RevokeToken(token string)
- disconnectLocked · method · L114-L125 — func (p *cdpProxy) disconnectLocked(token string)
- disconnectAll · method · L127-L131 — func (p *cdpProxy) disconnectAll()
- authenticate · method · L135-L166 — func (p *cdpProxy) authenticate(r *http.Request) (token, holder, restPath string, ok bool)
- ServeHTTP · method · L168-L218 — func (p *cdpProxy) ServeHTTP(w http.ResponseWriter, r *http.Request)
- handleWS · method · L222-L364 — func (p *cdpProxy) handleWS(w http.ResponseWriter, r *http.Request, token, holder string, conn *cdpConn, epoch uint64)
