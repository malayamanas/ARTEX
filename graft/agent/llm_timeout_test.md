# agent/llm_timeout_test.go

- waitForGoroutinesToSettle · function · L22-L35 — func waitForGoroutinesToSettle(t *testing.T, maxAllowed int)
- TestLLMTimeoutEnvParsing · function · L37-L102 — func TestLLMTimeoutEnvParsing(t *testing.T)
- TestLLMTransportResponseHeaderTimeout · function · L104-L158 — func TestLLMTransportResponseHeaderTimeout(t *testing.T)
- TestLLMRequestTimeoutBoundsASilentEndpoint · function · L162-L209 — func TestLLMRequestTimeoutBoundsASilentEndpoint(t *testing.T)
- TestLLMTransportStreamIdleTimeout · function · L211-L281 — func TestLLMTransportStreamIdleTimeout(t *testing.T)
- TestLLMTransportActiveStreamSurvivesPastTimeout · function · L283-L342 — func TestLLMTransportActiveStreamSurvivesPastTimeout(t *testing.T)
- TestLLMTransportPreservesProxyAndExtraBody · function · L344-L432 — func TestLLMTransportPreservesProxyAndExtraBody(t *testing.T)
- TestLLMTransportCallerCancelNotMisclassifiedAsTimeout · function · L434-L483 — func TestLLMTransportCallerCancelNotMisclassifiedAsTimeout(t *testing.T)
- eofOnCancelReadCloser · struct · L485-L492 — eofOnCancelReadCloser
- Read · method · L494-L509 — func (r *eofOnCancelReadCloser) Read(p []byte) (int, error)
- Close · method · L511-L511 — func (r *eofOnCancelReadCloser) Close() error
- scriptedReadResult · struct · L513-L516 — scriptedReadResult
- scriptedReadCloser · struct · L518-L521 — scriptedReadCloser
- Read · method · L523-L531 — func (s *scriptedReadCloser) Read(p []byte) (int, error)
- Close · method · L533-L533 — func (s *scriptedReadCloser) Close() error
- TestLLMIdleTimeoutReadCloserEOFHandling · function · L535-L809 — func TestLLMIdleTimeoutReadCloserEOFHandling(t *testing.T)
