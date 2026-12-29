# server/egress_denials.go

- taskEgressDenials · method · L23-L50 — func (s *Server) taskEgressDenials(taskID int64) []agent.EgressDeniedHost
- egressDenials · function · L54-L84 — func egressDenials(entries []sandbox.EgressLogEntry, grants []db.ScopeEgress) []agent.EgressDeniedHost
- last · struct · L55-L57 — last
- egressGranted · function · L91-L126 — func egressGranted(host string, grants []db.ScopeEgress) bool
