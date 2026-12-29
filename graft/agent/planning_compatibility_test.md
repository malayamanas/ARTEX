# agent/planning_compatibility_test.go

- impactProvider · struct · L15-L18 — impactProvider
- Complete · method · L20-L24 — func (p *impactProvider) Complete(ctx context.Context, r llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L25-L27 — func (p *impactProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- impactTool · function · L28-L31 — func impactTool(name string, args any) llm.Message
- impactText · function · L32-L34 — func impactText() llm.Message
- impactFixture · function · L35-L49 — func impactFixture(t *testing.T) (*db.DB, *db.ExplorationStore, int64)
- impactRecord · function · L50-L55 — func impactRecord(t *testing.T, v map[string]any)
- TestPlanningPreservesBudgetSettlement · function · L59-L116 — func TestPlanningPreservesBudgetSettlement(t *testing.T)
