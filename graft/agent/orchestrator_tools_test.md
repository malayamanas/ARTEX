# agent/orchestrator_tools_test.go

- captureToolNamesProvider · struct · L19-L22 — captureToolNamesProvider
- record · method · L24-L34 — func (p *captureToolNamesProvider) record(req llm.CompletionRequest)
- seen · method · L36-L44 — func (p *captureToolNamesProvider) seen() map[string]bool
- Complete · method · L46-L49 — func (p *captureToolNamesProvider) Complete(_ context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L51-L57 — func (p *captureToolNamesProvider) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- dummyTool · function · L59-L63 — func dummyTool(name string) actool.CoreTool
- toolNameSet · function · L65-L71 — func toolNameSet(tools []actool.CoreTool) map[string]bool
- TestOrchestratorAgentsExcludeExecutionTools · function · L77-L217 — func TestOrchestratorAgentsExcludeExecutionTools(t *testing.T)
- TestAutoBuiltinSeedsAndPromptContract · function · L219-L246 — func TestAutoBuiltinSeedsAndPromptContract(t *testing.T)
