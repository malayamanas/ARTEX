# server/stall_escalation.go

- escalationAfterStalls · function · L40-L46 — func escalationAfterStalls() int
- stallEscalation · struct · L50-L59 — stallEscalation
- stallEscalationKey · struct · L61-L61 — stallEscalationKey
- stallEscalationFrom · function · L65-L71 — func stallEscalationFrom(ctx context.Context) *stallEscalation
- escalationSetting · function · L75-L89 — func escalationSetting(ctx context.Context, t *Task) (setting string, byName bool)
- withStallEscalation · method · L94-L117 — func (s *Server) withStallEscalation(ctx context.Context, t *Task, intent *db.Node) context.Context
- hostStalls · method · L124-L165 — func (e *Engine) hostStalls(ctx context.Context, t *Task, intent *db.Node) (int, string, error)
- withPlannerEscalation · method · L171-L200 — func (s *Server) withPlannerEscalation(ctx context.Context, t *Task, planner *agent.Planner) context.Context
- escalate · method · L204-L235 — func (s *Server) escalate(ctx context.Context, t *Task, setting string, byName bool, agentKey string, intentID int64, reason string) context.Context
- escalationProfileID · method · L241-L263 — func (s *Server) escalationProfileID(setting string, byName bool) (int64, error)
- turnMaxTokens · function · L265-L270 — func turnMaxTokens(configured int) int
- apply · method · L274-L286 — func (e *stallEscalation) apply(sel *taskLLMSelection) bool
- request · method · L291-L296 — func (e *stallEscalation) request(req llm.CompletionRequest) llm.CompletionRequest
- fallBack · method · L301-L307 — func (e *stallEscalation) fallBack(ctx context.Context, cause error) bool
- giveUp · method · L309-L313 — func (e *stallEscalation) giveUp(cause error)
- stayNormal · method · L316-L323 — func (e *stallEscalation) stayNormal(cause error)
- run · method · L326-L331 — func (e *stallEscalation) run() string
- trace · method · L333-L343 — func (e *stallEscalation) trace(summary, reason string, previous, next *llmAuditProfile)
