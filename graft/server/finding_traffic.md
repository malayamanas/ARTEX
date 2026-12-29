# server/finding_traffic.go

- evidenceStore · method · L29-L31 — func (s *Server) evidenceStore() *evidence.Store
- scopedFindingRecorder · struct · L36-L39 — scopedFindingRecorder
- TrafficScopeForTask · method · L41-L61 — func (r scopedFindingRecorder) TrafficScopeForTask(ctx context.Context, taskID int64, trafficID string) (agent.VerifiedScope, bool, error)
- FindingCallbacks · method · L68-L112 — func (r scopedFindingRecorder) FindingCallbacks(ctx context.Context, taskID int64, x traffic.AccessExchange) (int, error)
- taskFindingRecorder · method · L114-L120 — func (s *Server) taskFindingRecorder() agent.FindingRecorder
- seedFindingTrafficTools · method · L125-L176 — func (s *Server) seedFindingTrafficTools()
- registerFindingTraffic · method · L178-L187 — func (s *Server) registerFindingTraffic(mux *apiMux)
- evidenceError · function · L189-L198 — func evidenceError(w http.ResponseWriter, err error)
- findingTrafficAccess · method · L200-L232 — func (s *Server) findingTrafficAccess(w http.ResponseWriter, r *http.Request, write bool) (int64, bool)
- trafficSummary · function · L234-L242 — func trafficSummary(in *db.FindingTraffic) *db.FindingTraffic
- getFindingTraffic · method · L244-L255 — func (s *Server) getFindingTraffic(w http.ResponseWriter, r *http.Request)
- bindFindingTraffic · method · L257-L279 — func (s *Server) bindFindingTraffic(w http.ResponseWriter, r *http.Request)
- editFindingTraffic · method · L281-L329 — func (s *Server) editFindingTraffic(w http.ResponseWriter, r *http.Request)
- evidencePreview · struct · L331-L338 — evidencePreview
- readEvidencePreview · function · L340-L381 — func readEvidencePreview(store *evidence.Store, snapshot db.TrafficEvidenceSnapshot, side string, offset, length int64) (out evidencePreview, err error)
- getFindingTrafficDetail · method · L383-L412 — func (s *Server) getFindingTrafficDetail(w http.ResponseWriter, r *http.Request)
- getFindingTrafficBody · method · L414-L465 — func (s *Server) getFindingTrafficBody(w http.ResponseWriter, r *http.Request)
- toolGetFindingTraffic · method · L467-L513 — func (s *Server) toolGetFindingTraffic() actool.CoreTool
