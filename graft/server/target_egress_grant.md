# server/target_egress_grant.go

- egressScopeEntry · struct · L21-L24 — egressScopeEntry
- egressScopeFromTarget · function · L31-L69 — func egressScopeFromTarget(t db.InterceptTarget) []egressScopeEntry
- grantPinnedTarget · method · L75-L108 — func (s *Server) grantPinnedTarget(tx *sql.Tx, taskID int64, target db.InterceptTarget) ([]string, error)
- egressGrantFields · function · L110-L118 — func egressGrantFields(granted []string, err error) ([]string, string)
- applyEgressGrant · function · L120-L126 — func applyEgressGrant(resp map[string]any, granted []string, err error)
