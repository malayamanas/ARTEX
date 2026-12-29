# server/task_llm_escalation_test.go

- failingProvider · struct · L13-L13 — failingProvider
- Stream · method · L15-L17 — func (f *failingProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L19-L21 — func (f *failingProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestEscalationAdvancesAfterConsecutiveFailures · function · L23-L79 — func TestEscalationAdvancesAfterConsecutiveFailures(t *testing.T)
