# agent/cut_calls_test.go

- turnsProvider · struct · L22-L27 — turnsProvider
- Stream · method · L29-L48 — func (p *turnsProvider) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L51-L70 — func (p *turnsProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- callEvents · function · L72-L78 — func callEvents(id, name string, args ...string) []llm.StreamEvent
- turn · function · L80-L86 — func turn(stop string, calls ...[]llm.StreamEvent) []llm.StreamEvent
- noteTool · function · L90-L98 — func noteTool(ran *[]string, mu *sync.Mutex) actool.CoreTool
- TestCutToolCallIsNotRunAndTheModelIsTold · function · L100-L161 — func TestCutToolCallIsNotRunAndTheModelIsTold(t *testing.T)
- TestCallCutByABrokenStreamIsNotRun · function · L165-L187 — func TestCallCutByABrokenStreamIsNotRun(t *testing.T)
- TestCutReplyWithoutACallIsLeftAlone · function · L190-L197 — func TestCutReplyWithoutACallIsLeftAlone(t *testing.T)
- innerHooks · struct · L200-L200 — innerHooks
- PreToolUse · method · L202-L205 — func (h innerHooks) PreToolUse(_ context.Context, _ string, in []byte) (bool, string, []byte)
- PostToolUse · method · L206-L206 — func (h innerHooks) PostToolUse(context.Context, string, []byte, []byte, bool)
- Stop · method · L207-L210 — func (h innerHooks) Stop(context.Context, []llm.Message) (bool, []string, string)
- TestCutCallHooksKeepTheInnerHooks · function · L212-L229 — func TestCutCallHooksKeepTheInnerHooks(t *testing.T)
- TestCutCallMarkIsRecognisedOnlyWhole · function · L231-L240 — func TestCutCallMarkIsRecognisedOnlyWhole(t *testing.T)
- TestCutCallProviderKeepsTheEventOrder · function · L244-L272 — func TestCutCallProviderKeepsTheEventOrder(t *testing.T)
- TestCutCallProviderHoldsUsageBeforeMaxTokensAndPreservesOrder · function · L277-L365 — func TestCutCallProviderHoldsUsageBeforeMaxTokensAndPreservesOrder(t *testing.T)
- TestSilentEOFWithIncompleteArgsIsRefused · function · L369-L404 — func TestSilentEOFWithIncompleteArgsIsRefused(t *testing.T)
