# llmrec/llmrec_test.go

- completeProvider · struct · L15-L15 — completeProvider
- Stream · method · L17-L19 — func (completeProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L21-L29 — func (completeProvider) Complete(context.Context, llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestTaskIDContextUsesExplicitRegistryID · function · L31-L42 — func TestTaskIDContextUsesExplicitRegistryID(t *testing.T)
- TestParseSessionFallbackIsExplorationScoped · function · L44-L52 — func TestParseSessionFallbackIsExplorationScoped(t *testing.T)
- TestCompleteForwardsAtomicResponse · function · L54-L69 — func TestCompleteForwardsAtomicResponse(t *testing.T)
- TestUsageSinkSeesMeteredCalls · function · L72-L95 — func TestUsageSinkSeesMeteredCalls(t *testing.T)
- TestProfileUsageSinkSeesProfileAndUsage · function · L97-L125 — func TestProfileUsageSinkSeesProfileAndUsage(t *testing.T)
- call · struct · L98-L101 — call
- TestStopSinkSeesFinalStopReason · function · L129-L150 — func TestStopSinkSeesFinalStopReason(t *testing.T)
- refusalStreamProvider · struct · L155-L155 — refusalStreamProvider
- Stream · method · L157-L167 — func (refusalStreamProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- meteredStreamProvider · struct · L169-L169 — meteredStreamProvider
- Stream · method · L171-L181 — func (meteredStreamProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- TestSideUsageRecordedOnceOnConsumerCancellation · function · L183-L230 — func TestSideUsageRecordedOnceOnConsumerCancellation(t *testing.T)
