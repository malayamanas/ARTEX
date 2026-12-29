# agent/planner_progress.go

- planningWait · struct · L20-L23 — planningWait
- planningOutcome · struct · L24-L27 — planningOutcome
- set · method · L29-L29 — func (o *planningOutcome) set(w planningWait)
- get · method · L30-L30 — func (o *planningOutcome) get() *planningWait
- PlanningNoProgressError · struct · L32-L42 — PlanningNoProgressError
- Error · method · L44-L46 — func (e *PlanningNoProgressError) Error() string
- planningProvider · struct · L52-L56 — planningProvider
- observe · method · L58-L62 — func (p *planningProvider) observe(stop string)
- Complete · method · L63-L70 — func (p *planningProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L71-L84 — func (p *planningProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- reportPlanningWait · method · L88-L107 — func (t *ToolSet) reportPlanningWait() actool.CoreTool
- Plan · method · L111-L256 — func (p *Planner) Plan(ctx context.Context, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, goal string, triggers []TriggerEvent, hooks harness.HookRunner, emit func(db.Activity)) (_ bool, _ string, err error)
- checkPlanningProgress · method · L258-L309 — func (p *Planner) checkPlanningProgress(ctx context.Context, ts *db.ExplorationStore, tools *ToolSet, before db.PlanningSnapshot, terminal harness.TerminalReason, refused bool, toolErrors []string) error
