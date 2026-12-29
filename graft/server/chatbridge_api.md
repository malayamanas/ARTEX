# server/chatbridge_api.go

- chatBridgeDTO · struct · L22-L33 — chatBridgeDTO
- chatBridgeRequest · struct · L35-L41 — chatBridgeRequest
- chatBridgeDTO · method · L43-L67 — func (s *Server) chatBridgeDTO(kind string, b *db.ChatBridge) chatBridgeDTO
- chatBridgeKind · function · L70-L78 — func chatBridgeKind(w http.ResponseWriter, r *http.Request) (chatbridge.Transport, bool)
- chatBridgeList · method · L80-L95 — func (s *Server) chatBridgeList(w http.ResponseWriter, r *http.Request)
- chatBridgeSave · method · L97-L178 — func (s *Server) chatBridgeSave(w http.ResponseWriter, r *http.Request)
- chatBridgeTest · method · L182-L214 — func (s *Server) chatBridgeTest(w http.ResponseWriter, r *http.Request)
- cfgHas · function · L216-L223 — func cfgHas(cfg map[string]any, keys []string) bool
- secretsChanged · function · L225-L232 — func secretsChanged(tr chatbridge.Transport, before, after map[string]any) bool
