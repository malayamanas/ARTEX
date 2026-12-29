# server/planner_progress_test.go

- planningLoopProvider · struct · L15-L18 — planningLoopProvider
- Complete · method · L20-L23 — func (p *planningLoopProvider) Complete(ctx context.Context, r llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L24-L26 — func (p *planningLoopProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- planningText · function · L27-L29 — func planningText(text string) llm.Message
- planningTool · function · L30-L33 — func planningTool(name string, input any) llm.Message
- planningLoopFixture · function · L34-L59 — func planningLoopFixture(t *testing.T) (*Manager, *Task, *Engine)
- fixtureWorker · function · L60-L71 — func fixtureWorker(t *testing.T) (*agent.Worker, *planningLoopProvider)
- waitPlanning · function · L72-L82 — func waitPlanning(t *testing.T, limit time.Duration, check func() bool)
- TestPlannerProgressEngineDispatchClaimExecute · function · L84-L113 — func TestPlannerProgressEngineDispatchClaimExecute(t *testing.T)
- TestPlannerProgressEngineRestartAndResume · function · L115-L142 — func TestPlannerProgressEngineRestartAndResume(t *testing.T)
- TestPlannerProgressEngineRecoveryDeadline · function · L144-L170 — func TestPlannerProgressEngineRecoveryDeadline(t *testing.T)
