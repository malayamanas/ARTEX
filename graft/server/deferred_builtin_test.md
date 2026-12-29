# server/deferred_builtin_test.go

- specialisedTools · function · L24-L37 — func specialisedTools() []string
- TestDeferrableBuiltinNames · function · L42-L59 — func TestDeferrableBuiltinNames(t *testing.T)
- requestLog · struct · L62-L66 — requestLog
- Stream · method · L68-L73 — func (p *requestLog) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- TestDeferredBuiltinToolsInWorkerRuns · function · L77-L212 — func TestDeferredBuiltinToolsInWorkerRuns(t *testing.T)
- run · struct · L91-L96 — run
- TestToolCallTriggerSeesDeferredBuiltinTool · function · L216-L261 — func TestToolCallTriggerSeesDeferredBuiltinTool(t *testing.T)
