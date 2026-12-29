# server/proxy_pool.go

- proxyPoolDTO · struct · L23-L40 — proxyPoolDTO
- proxyPoolEntryDTO · function · L42-L46 — func proxyPoolEntryDTO(e db.ProxyPoolEntry) proxyPoolDTO
- proxyPoolCreateReq · struct · L48-L52 — proxyPoolCreateReq
- proxyPoolPatchReq · struct · L54-L58 — proxyPoolPatchReq
- proxyPoolWriteErr · function · L61-L73 — func proxyPoolWriteErr(w http.ResponseWriter, err error)
- proxyPoolStoreErr · function · L79-L82 — func proxyPoolStoreErr(w http.ResponseWriter, err error)
- proxyPoolList · method · L84-L99 — func (s *Server) proxyPoolList(w http.ResponseWriter, r *http.Request)
- proxyPoolCreate · method · L103-L124 — func (s *Server) proxyPoolCreate(w http.ResponseWriter, r *http.Request)
- proxyPoolUpdate · method · L126-L152 — func (s *Server) proxyPoolUpdate(w http.ResponseWriter, r *http.Request)
- proxyPoolActivate · method · L159-L177 — func (s *Server) proxyPoolActivate(w http.ResponseWriter, r *http.Request)
- rebuildAgentsForProxy · method · L181-L191 — func (s *Server) rebuildAgentsForProxy() string
- proxyPoolDelete · method · L193-L208 — func (s *Server) proxyPoolDelete(w http.ResponseWriter, r *http.Request)
- globalProxyView · method · L214-L228 — func (s *Server) globalProxyView() (proxy string, entry map[string]any)
