# agent/task_brief_test.go

- TestCheckActiveLeaseForNewIntentNeutralizesForgedHolderSummary · function · L20-L51 — func TestCheckActiveLeaseForNewIntentNeutralizesForgedHolderSummary(t *testing.T)
- TestLeaseHolderSummaryForgedPlatformVoiceIsNeutralized · function · L53-L85 — func TestLeaseHolderSummaryForgedPlatformVoiceIsNeutralized(t *testing.T)
- TestTaskBriefAndCompetingMutatingIntentRejection · function · L87-L237 — func TestTaskBriefAndCompetingMutatingIntentRejection(t *testing.T)
- captureLaunchPromptProvider · struct · L239-L242 — captureLaunchPromptProvider
- record · method · L244-L260 — func (p *captureLaunchPromptProvider) record(req llm.CompletionRequest)
- firstUserText · method · L262-L266 — func (p *captureLaunchPromptProvider) firstUserText() string
- Complete · method · L268-L271 — func (p *captureLaunchPromptProvider) Complete(_ context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L273-L279 — func (p *captureLaunchPromptProvider) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
