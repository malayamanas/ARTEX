# agent/side_questions_test.go

- sideAgentProvider · struct · L19-L22 — sideAgentProvider
- Stream · method · L24-L48 — func (p *sideAgentProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L49-L56 — func (p *sideAgentProvider) Complete(_ context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestSideActualChatCheckpointToolResultAndTranscriptIsolation · function · L58-L126 — func TestSideActualChatCheckpointToolResultAndTranscriptIsolation(t *testing.T)
