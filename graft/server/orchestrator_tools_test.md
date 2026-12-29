# server/orchestrator_tools_test.go

- captureToolsLLM · struct · L18-L21 — captureToolsLLM
- record · method · L23-L33 — func (p *captureToolsLLM) record(req llm.CompletionRequest)
- set · method · L35-L43 — func (p *captureToolsLLM) set() map[string]bool
- Complete · method · L45-L48 — func (p *captureToolsLLM) Complete(_ context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L50-L56 — func (p *captureToolsLLM) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- TestServerOrchestratorToolsAndCrossTaskGoals · function · L67-L203 — func TestServerOrchestratorToolsAndCrossTaskGoals(t *testing.T)
