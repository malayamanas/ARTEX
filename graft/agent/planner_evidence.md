# agent/planner_evidence.go

- triggerNodeIDs · function · L20-L52 — func triggerNodeIDs(evs []TriggerEvent, finding func(summary string) (int64, error), facts func(intentID int64) ([]int64, error)) ([]int64, error)
- triggerNodesBlock · function · L58-L68 — func triggerNodesBlock(ts *db.ExplorationStore, evs []TriggerEvent, env dataEnvelope) string
- triggerNodes · function · L70-L90 — func triggerNodes(ts *db.ExplorationStore, evs []TriggerEvent) ([]*db.Node, error)
- renderTriggerNodes · function · L92-L114 — func renderTriggerNodes(nodes []*db.Node, env dataEnvelope) string
