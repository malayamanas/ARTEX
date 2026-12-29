# agent/noa_budget_test.go

- TestWorkerNoaBudgetRefusalKeepsSentinelThroughHarness · function · L19-L28 — func TestWorkerNoaBudgetRefusalKeepsSentinelThroughHarness(t *testing.T)
- countingProvider · struct · L31-L31 — countingProvider
- Stream · method · L33-L40 — func (p *countingProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L42-L45 — func (p *countingProvider) Complete(context.Context, llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- withNoaEnable · function · L48-L53 — func withNoaEnable(t *testing.T, fn func(*agentcore.Options, noaadapter.Options) error)
- TestEnableNoaUsesConfiguredWindow · function · L55-L87 — func TestEnableNoaUsesConfiguredWindow(t *testing.T)
- irreducibleRequest · function · L89-L91 — func irreducibleRequest() llm.CompletionRequest
- TestNoaBudgetRefusesIrreducibleRequestBeforeTransport · function · L93-L136 — func TestNoaBudgetRefusesIrreducibleRequestBeforeTransport(t *testing.T)
- TestEnableNoaFailureKeepsBuiltInCompaction · function · L138-L155 — func TestEnableNoaFailureKeepsBuiltInCompaction(t *testing.T)
- TestNoaBudgetCountsReplayedThinkingPayloads · function · L160-L185 — func TestNoaBudgetCountsReplayedThinkingPayloads(t *testing.T)
