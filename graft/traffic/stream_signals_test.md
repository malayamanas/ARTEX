# traffic/stream_signals_test.go

- openWS · function · L23-L37 — func openWS(t *testing.T, tr *Traffic, host, path string) (id string, send func(messages ...string))
- hostSignals · function · L39-L46 — func hostSignals(t *testing.T, tr *Traffic, host string) []PassiveSignal
- streamLeads · function · L49-L58 — func streamLeads(signals []PassiveSignal) []string
- quoteJSON · function · L60-L63 — func quoteJSON(s string) string
- TestStreamMessagesGiveLeads · function · L65-L120 — func TestStreamMessagesGiveLeads(t *testing.T)
- TestStreamLeadNamesItsMessage · function · L123-L131 — func TestStreamLeadNamesItsMessage(t *testing.T)
- TestStreamAPILead · function · L133-L194 — func TestStreamAPILead(t *testing.T)
- TestStreamSignalsBounds · function · L196-L257 — func TestStreamSignalsBounds(t *testing.T)
- TestStreamSignalsSkipBinary · function · L260-L271 — func TestStreamSignalsSkipBinary(t *testing.T)
- scanCounter · function · L273-L277 — func scanCounter(tr *Traffic) *int
- TestStreamMessagesRefreshOnlyTheirHost · function · L281-L306 — func TestStreamMessagesRefreshOnlyTheirHost(t *testing.T)
- TestStreamScanBounds · function · L308-L342 — func TestStreamScanBounds(t *testing.T)
- TestStreamScanSurvivesALostMessage · function · L346-L373 — func TestStreamScanSurvivesALostMessage(t *testing.T)
- TestSuspectedDecoysWithStreams · function · L377-L428 — func TestSuspectedDecoysWithStreams(t *testing.T)
