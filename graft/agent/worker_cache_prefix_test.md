# agent/worker_cache_prefix_test.go

- captureReqProvider · struct · L21-L24 — captureReqProvider
- Stream · method · L26-L39 — func (p *captureReqProvider) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L41-L46 — func (p *captureReqProvider) Complete(_ context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- last · method · L48-L55 — func (p *captureReqProvider) last() llm.CompletionRequest
- TestAssembleWorkerSystemFlagOffAndOnByteExact · function · L57-L136 — func TestAssembleWorkerSystemFlagOffAndOnByteExact(t *testing.T)
- TestCachePrefixEnabledDefaultsOnWithOptOut · function · L138-L161 — func TestCachePrefixEnabledDefaultsOnWithOptOut(t *testing.T)
- TestWorkerExecuteCachePrefixEndToEnd · function · L163-L361 — func TestWorkerExecuteCachePrefixEndToEnd(t *testing.T)
