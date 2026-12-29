# agent/goal_gate.go

- validateGoalProof · method · L83-L89 — func (t *ToolSet) validateGoalProof(ctx context.Context, goal, evidence *db.Node) (string, *db.FindingProofFence)
- capabilityGoalRefusal · function · L93-L130 — func capabilityGoalRefusal(goal, evidence *db.Node) string
- isCapabilityGoal · function · L132-L139 — func isCapabilityGoal(text string) bool
- flattenGoal · function · L142-L144 — func flattenGoal(text string) string
- isRootPrivilegeGoal · function · L146-L149 — func isRootPrivilegeGoal(text string) bool
- isNegativeStatement · function · L153-L155 — func isNegativeStatement(text string) bool
- isNegativeStatementFor · function · L157-L174 — func isNegativeStatementFor(text string, rootOnly bool) bool
