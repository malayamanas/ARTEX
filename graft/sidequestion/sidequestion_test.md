# sidequestion/sidequestion_test.go

- fakeProvider · struct · L19-L22 — fakeProvider
- Stream · method · L24-L26 — func (p fakeProvider) Stream(ctx context.Context, r llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L27-L29 — func (p fakeProvider) Complete(ctx context.Context, r llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- assistant · function · L30-L32 — func assistant(text string) llm.Message
- fixture · function · L33-L40 — func fixture() llm.CompletionRequest
- TestCheckpointDeepCopyAndBoundaries · function · L42-L81 — func TestCheckpointDeepCopyAndBoundaries(t *testing.T)
- mustJSON · function · L83-L90 — func mustJSON(t *testing.T, v any) []byte
- TestSnapshotExcludesPartialStreamAndSelectsPoolMember · function · L92-L125 — func TestSnapshotExcludesPartialStreamAndSelectsPoolMember(t *testing.T)
- TestServiceNoToolsAndUsageOnFailure · function · L127-L164 — func TestServiceNoToolsAndUsageOnFailure(t *testing.T)
- TestMainSideConcurrencyAndIndependentCancellation · function · L166-L233 — func TestMainSideConcurrencyAndIndependentCancellation(t *testing.T)
