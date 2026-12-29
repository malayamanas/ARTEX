# traffic/deception_test.go

- hintProvenanceMap · function · L11-L17 — func hintProvenanceMap(hints []RouteHint) map[string]RouteProvenance
- TestExtractDeceptionRouteHintsProvenanceAndPromotion · function · L19-L73 — func TestExtractDeceptionRouteHintsProvenanceAndPromotion(t *testing.T)
- recordDeceptionExchange · function · L75-L92 — func recordDeceptionExchange(t *testing.T, tr *Traffic, taskID, method, path string, status int, reqHeaders, respHeaders http.Header, respBody string)
- decoyBaselineHeaders · function · L94-L103 — func decoyBaselineHeaders() http.Header
- decoyMockHeaders · function · L105-L107 — func decoyMockHeaders() http.Header
- recordDecoyBaseline · function · L109-L118 — func recordDecoyBaseline(t *testing.T, tr *Traffic, taskID string, extraPageBody string)
- testDecoySignals · function · L120-L133 — func testDecoySignals(t *testing.T, tr *Traffic, taskID int64, host string) []PassiveSignal
- TestSuspectedDecoyTrapChainQuarantineAndTaskIsolation · function · L135-L209 — func TestSuspectedDecoyTrapChainQuarantineAndTaskIsolation(t *testing.T)
- TestSuspectedDecoyTrapRequiresBaselineFive · function · L211-L225 — func TestSuspectedDecoyTrapRequiresBaselineFive(t *testing.T)
- TestDeceptionProvenanceEdgeCasesAndDeepChain · function · L227-L277 — func TestDeceptionProvenanceEdgeCasesAndDeepChain(t *testing.T)
- TestCausalCandidateVhostsRejectsHTTPProtocolTokens · function · L279-L325 — func TestCausalCandidateVhostsRejectsHTTPProtocolTokens(t *testing.T)
