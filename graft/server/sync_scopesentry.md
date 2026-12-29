# server/sync_scopesentry.go

- findMCPByName · method · L34-L40 — func (s *Server) findMCPByName(name string) (*db.MCPServer, error)
- selectMCPByName · function · L46-L76 — func selectMCPByName(all []*db.MCPServer, name string) *db.MCPServer
- scopeSentryClient · method · L80-L92 — func (s *Server) scopeSentryClient(ctx context.Context) (*mcphttp.Client, error)
- envHasValue · function · L96-L103 — func envHasValue(raw json.RawMessage) bool
- syncSSStatus · method · L107-L146 — func (s *Server) syncSSStatus(w http.ResponseWriter, r *http.Request)
- syncSSDatasource · method · L151-L195 — func (s *Server) syncSSDatasource(w http.ResponseWriter, r *http.Request)
- syncSSProjects · method · L199-L218 — func (s *Server) syncSSProjects(w http.ResponseWriter, r *http.Request)
- syncSSTasks · method · L222-L239 — func (s *Server) syncSSTasks(w http.ResponseWriter, r *http.Request)
- ssSyncReq · struct · L243-L249 — ssSyncReq
- syncSSRun · method · L251-L372 — func (s *Server) syncSSRun(w http.ResponseWriter, r *http.Request)
- ssProjectMeta · method · L376-L394 — func (s *Server) ssProjectMeta(ctx context.Context, cl *mcphttp.Client, projectID string) (name string, roots []string, err error)
- ssPageAll · method · L399-L429 — func (s *Server) ssPageAll(ctx context.Context, cl *mcphttp.Client, ssType string, filter map[string]any, pageSize int) (items []json.RawMessage, truncated bool, err error)
- ssIngest · method · L433-L512 — func (s *Server) ssIngest(as *db.AssetStore, assetType string, raw json.RawMessage, synced map[string]int) string
- queryInt · function · L515-L522 — func queryInt(r *http.Request, key string, def int) int
- scopeSentryListCall · method · L524-L550 — func (s *Server) scopeSentryListCall(w http.ResponseWriter, r *http.Request, tool string) (string, bool)
