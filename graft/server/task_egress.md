# server/task_egress.go

- taskEgressResponse · struct · L33-L44 — taskEgressResponse
- taskEgress · method · L50-L83 — func (s *Server) taskEgress(w http.ResponseWriter, r *http.Request)
- countTaskAllowRules · function · L89-L98 — func countTaskAllowRules(pg *db.DB, tid int64) int
- tailEgressLog · function · L104-L106 — func tailEgressLog(dataDir, taskID string) (written bool, size int64, mtime string, entries []sandbox.EgressLogEntry, truncated bool)
- tailEgressLogN · function · L109-L172 — func tailEgressLogN(dataDir, taskID string, maxEntries int) (written bool, size int64, mtime string, entries []sandbox.EgressLogEntry, truncated bool)
- egressAuditCursor · struct · L179-L187 — egressAuditCursor
- newStartupEgressCursor · function · L193-L227 — func newStartupEgressCursor(dataDir, taskID string) *egressAuditCursor
- readNewEgressLog · function · L234-L338 — func readNewEgressLog(dataDir, taskID string, cur *egressAuditCursor) ([]sandbox.EgressLogEntry, error)
