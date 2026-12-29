# agent/providerstop_test.go

- stopProvider · struct · L17-L17 — stopProvider
- Stream · method · L19-L29 — func (p stopProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L31-L33 — func (p stopProvider) Complete(context.Context, llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- streamUnder · function · L36-L44 — func streamUnder(t *testing.T, ctx context.Context, stop string)
- TestIsRefusalStop · function · L46-L55 — func TestIsRefusalStop(t *testing.T)
- TestStopTrackerFedByRecorder · function · L59-L82 — func TestStopTrackerFedByRecorder(t *testing.T)
- TestTerminalTextNamesProviderRefusal · function · L84-L113 — func TestTerminalTextNamesProviderRefusal(t *testing.T)
