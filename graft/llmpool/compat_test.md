# llmpool/compat_test.go

- compatFakeProvider · struct · L13-L19 — compatFakeProvider
- Complete · method · L21-L33 — func (p *compatFakeProvider) Complete(_ context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- thinking · method · L35-L43 — func (p *compatFakeProvider) thinking() []string
- TestPoolCompatibilityRetryIsPerMemberAndSuccess · function · L47-L66 — func TestPoolCompatibilityRetryIsPerMemberAndSuccess(t *testing.T)
- TestPoolCompatibilityRetryDoesNotLeakAcrossFailover · function · L68-L87 — func TestPoolCompatibilityRetryDoesNotLeakAcrossFailover(t *testing.T)
- TestPoolPersistentCompatibilityRejectionIsMarked · function · L89-L106 — func TestPoolPersistentCompatibilityRejectionIsMarked(t *testing.T)
- TestPoolQuotaErrorWithCompatibilityKeywordsDoesNotCompatRetry · function · L108-L121 — func TestPoolQuotaErrorWithCompatibilityKeywordsDoesNotCompatRetry(t *testing.T)
- TestPoolPersistentHTTP400CompatibilityRejectionDoesNotFailover · function · L126-L145 — func TestPoolPersistentHTTP400CompatibilityRejectionDoesNotFailover(t *testing.T)
- TestPoolDoesNotRetryAlreadyMarkedCompatibilityError · function · L149-L165 — func TestPoolDoesNotRetryAlreadyMarkedCompatibilityError(t *testing.T)
- TestPoolRetriedCompatibilityErrorAfterRequestTooLargeDoesNotFailover · function · L169-L204 — func TestPoolRetriedCompatibilityErrorAfterRequestTooLargeDoesNotFailover(t *testing.T)
- TestPoolIncomingBetweenToolsRequestRejectionIsMarked · function · L208-L228 — func TestPoolIncomingBetweenToolsRequestRejectionIsMarked(t *testing.T)
- usageSequenceProvider · struct · L230-L236 — usageSequenceProvider
- Complete · method · L238-L256 — func (p *usageSequenceProvider) Complete(_ context.Context, _ llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestPoolCompleteAccumulatesUsageAcrossAttempts · function · L258-L307 — func TestPoolCompleteAccumulatesUsageAcrossAttempts(t *testing.T)
- TestPoolHTTP400QuotaAfterCompatRetryFailsOver · function · L313-L335 — func TestPoolHTTP400QuotaAfterCompatRetryFailsOver(t *testing.T)
- TestPoolHTTP400UnsupportedBetweenToolsDoesNotFailover · function · L339-L361 — func TestPoolHTTP400UnsupportedBetweenToolsDoesNotFailover(t *testing.T)
- TestHTTPStatusParsingSharedForms · function · L363-L376 — func TestHTTPStatusParsingSharedForms(t *testing.T)
