# agent/decoy_evidence.go

- DecoyTrafficReader · interface · L16-L18 — DecoyTrafficReader
- checkFindingDecoys · method · L28-L44 — func (t *ToolSet) checkFindingDecoys(ctx context.Context, name string, refs []db.TrafficRef) string
- decoyGoalRefusal · method · L49-L62 — func (t *ToolSet) decoyGoalRefusal(ctx context.Context, goal, finding int64, trafficIDs []string) string
- onlyDecoys · function · L65-L81 — func onlyDecoys(ctx context.Context, reader DecoyTrafficReader, taskID int64, ids []string) (string, error)
- proofTrafficIDs · function · L85-L100 — func proofTrafficIDs(refs []db.TrafficRef) []string
