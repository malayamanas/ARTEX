# server/engine_emptyturn_test.go

- stopReasonProvider · struct · L18-L18 — stopReasonProvider
- Stream · method · L20-L30 — func (p stopReasonProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L32-L34 — func (p stopReasonProvider) Complete(context.Context, llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- runCtxAfter · function · L37-L47 — func runCtxAfter(t *testing.T, stop string) context.Context
- TestSteerHooksStopDoesNotRerunProviderRefusal · function · L52-L70 — func TestSteerHooksStopDoesNotRerunProviderRefusal(t *testing.T)
- assistantThinking · function · L74-L78 — func assistantThinking(text string) llm.Message
- TestIsThinkingOnlyTurn · function · L80-L117 — func TestIsThinkingOnlyTurn(t *testing.T)
- fakeHooks · struct · L121-L125 — fakeHooks
- PreToolUse · method · L127-L129 — func (f fakeHooks) PreToolUse(context.Context, string, []byte) (bool, string, []byte)
- PostToolUse · method · L130-L130 — func (f fakeHooks) PostToolUse(context.Context, string, []byte, []byte, bool)
- Stop · method · L131-L133 — func (f fakeHooks) Stop(context.Context, []llm.Message) (bool, []string, string)
- TestSteerHooksStopNudgesEmptyTurn · function · L135-L209 — func TestSteerHooksStopNudgesEmptyTurn(t *testing.T)
- TestRunIntentEmptyCompletionIsExhausted · function · L211-L250 — func TestRunIntentEmptyCompletionIsExhausted(t *testing.T)
- TestRunDetachedIntentTextOnlyCompletionIsDone · function · L252-L310 — func TestRunDetachedIntentTextOnlyCompletionIsDone(t *testing.T)
