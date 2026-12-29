# wire/waf_evasion_test.go

- wafTestRequest · struct · L24-L31 — wafTestRequest
- wafTestServer · struct · L33-L40 — wafTestServer
- startNaiveWAFServer · function · L42-L70 — func startNaiveWAFServer(t *testing.T, keyword string) *wafTestServer
- handle · method · L72-L131 — func (s *wafTestServer) handle(conn net.Conn)
- record · method · L133-L137 — func (s *wafTestServer) record(rec wafTestRequest)
- requestsSnapshot · method · L139-L145 — func (s *wafTestServer) requestsSnapshot() []wafTestRequest
- wafTestHTTPResponse · function · L147-L150 — func wafTestHTTPResponse(status int, reason, body string) string
- decodeTestChunked · function · L152-L185 — func decodeTestChunked(body []byte) ([]byte, error)
- decodeTestWAFCharset · function · L187-L204 — func decodeTestWAFCharset(body []byte, charset string) ([]byte, error)
- wafTestCompiledMap · function · L206-L226 — func wafTestCompiledMap(t *testing.T, req WAFDifferentialRequest) map[string]WAFCompiledVariant
- TestCompileWAFDifferentialFormVariantsBoundedAndDeterministic · function · L228-L366 — func TestCompileWAFDifferentialFormVariantsBoundedAndDeterministic(t *testing.T)
- TestCompileWAFDifferentialJSONUnicodeAndMultipartVariants · function · L368-L446 — func TestCompileWAFDifferentialJSONUnicodeAndMultipartVariants(t *testing.T)
- TestWAFDifferentialBypassesNaiveWAFWithPinnedDialAndSendCheck · function · L448-L535 — func TestWAFDifferentialBypassesNaiveWAFWithPinnedDialAndSendCheck(t *testing.T)
- TestWAFDifferentialJSONBypass · function · L537-L581 — func TestWAFDifferentialJSONBypass(t *testing.T)
- TestWAFDifferentialSendCheckFailureStopsRemainingVariants · function · L583-L629 — func TestWAFDifferentialSendCheckFailureStopsRemainingVariants(t *testing.T)
- TestWAFDifferentialPreservesBlockedProbeSendCheckOnVariants · function · L631-L670 — func TestWAFDifferentialPreservesBlockedProbeSendCheckOnVariants(t *testing.T)
- TestWAFDifferentialRequiresBlockedProbe403Or406 · function · L672-L700 — func TestWAFDifferentialRequiresBlockedProbe403Or406(t *testing.T)
