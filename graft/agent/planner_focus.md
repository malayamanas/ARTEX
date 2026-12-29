# agent/planner_focus.go

- compactPlanningContinuation · function · L10-L27 — func compactPlanningContinuation(n *db.Node) map[string]any
- openContinuations · method · L32-L60 — func (t *ToolSet) openContinuations(ctx context.Context, before int64, limit int, q string) (nodes []*db.Node, total int, more bool, err error)
- closedCheckpoints · function · L69-L122 — func closedCheckpoints(ts *db.ExplorationStore, nodes []*db.Node) (map[int64]bool, error)
- planningContinuations · method · L124-L141 — func (t *ToolSet) planningContinuations(ctx context.Context, before int64, limit int, q string) (map[string]any, error)
- planningFocusOverview · method · L142-L157 — func (t *ToolSet) planningFocusOverview(ctx context.Context, out map[string]any)
- listPlanningContinuations · method · L158-L174 — func (t *ToolSet) listPlanningContinuations() actool.CoreTool
- listGoalsSchema · function · L176-L178 — func listGoalsSchema() map[string]any
