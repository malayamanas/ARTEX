# server/traffic_hooks.go

- tamperHookReq · struct · L24-L32 — tamperHookReq
- tamperHookDTO · struct · L34-L49 — tamperHookDTO
- tamperHookVersionDTO · struct · L51-L63 — tamperHookVersionDTO
- tamperDryRunReq · struct · L65-L82 — tamperDryRunReq
- tamperHookInvalid · function · L86-L86 — func tamperHookInvalid(err error) error
- tamperHookWriteErr · function · L88-L97 — func tamperHookWriteErr(w http.ResponseWriter, err error)
- decodeTamperHookRow · function · L99-L111 — func decodeTamperHookRow(row db.TrafficTamperHook) (traffic.HookDef, error)
- tamperHookDTO · method · L113-L131 — func (m *Manager) tamperHookDTO(row db.TrafficTamperHook) tamperHookDTO
- reloadTamperHooks · method · L136-L174 — func (m *Manager) reloadTamperHooks()
- tamperListHooks · method · L176-L194 — func (s *Server) tamperListHooks(w http.ResponseWriter, r *http.Request)
- tamperCreateHook · method · L196-L225 — func (s *Server) tamperCreateHook(w http.ResponseWriter, r *http.Request)
- tamperUpdateHook · method · L227-L263 — func (s *Server) tamperUpdateHook(w http.ResponseWriter, r *http.Request)
- tamperDeleteHook · method · L265-L281 — func (s *Server) tamperDeleteHook(w http.ResponseWriter, r *http.Request)
- tamperToggleHook · method · L283-L311 — func (s *Server) tamperToggleHook(w http.ResponseWriter, r *http.Request)
- tamperListHookVersions · method · L313-L343 — func (s *Server) tamperListHookVersions(w http.ResponseWriter, r *http.Request)
- tamperRollbackHook · method · L345-L373 — func (s *Server) tamperRollbackHook(w http.ResponseWriter, r *http.Request)
- tamperDryRunHook · method · L375-L456 — func (s *Server) tamperDryRunHook(w http.ResponseWriter, r *http.Request)
