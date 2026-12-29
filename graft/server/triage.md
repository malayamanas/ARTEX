# server/triage.go

- triageClient · method · L25-L43 — func (s *Server) triageClient() agent.TriageClient
- triageHTTPClient · method · L51-L74 — func (s *Server) triageHTTPClient(baseURL string) *http.Client
- parseTriageMinConfidence · function · L76-L82 — func parseTriageMinConfidence(raw string) (float64, bool)
- applyTriageThreshold · method · L87-L98 — func (s *Server) applyTriageThreshold()
- triageMinConfidence · method · L101-L114 — func (s *Server) triageMinConfidence() float64
- triageProfileID · method · L117-L130 — func (s *Server) triageProfileID() int64
