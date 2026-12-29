# agent/wiretools_desync_test.go

- desyncTestServer · function · L17-L47 — func desyncTestServer(t *testing.T, total int, respond func(int) string) (string, <-chan string, func())
- TestRawHTTPDesyncProbeRecordsTaskScopedExchangesAndVHosts · function · L49-L122 — func TestRawHTTPDesyncProbeRecordsTaskScopedExchangesAndVHosts(t *testing.T)
- TestRawHTTPDesyncProbeRefusesOutOfScopeCarrier · function · L124-L142 — func TestRawHTTPDesyncProbeRefusesOutOfScopeCarrier(t *testing.T)
- TestRaceHTTPToolAttributesBetweenRoundTransportFailureToBetweenRequest · function · L144-L185 — func TestRaceHTTPToolAttributesBetweenRoundTransportFailureToBetweenRequest(t *testing.T)
- TestRaceHTTPToolRoundsOutputsBuckets · function · L187-L231 — func TestRaceHTTPToolRoundsOutputsBuckets(t *testing.T)
- failingAttemptRecorder · struct · L233-L237 — failingAttemptRecorder
- RecordWireExchange · method · L239-L247 — func (f *failingAttemptRecorder) RecordWireExchange(traffic.WireExchange) (string, error)
- TestRaceHTTPToolMarksErrorWhenAttemptRecordingFails · function · L249-L287 — func TestRaceHTTPToolMarksErrorWhenAttemptRecordingFails(t *testing.T)
- TestDesyncProbeSchemaOmitsCarrierRawWire · function · L289-L302 — func TestDesyncProbeSchemaOmitsCarrierRawWire(t *testing.T)
- TestRawHTTPDesyncProbeNotifiesTransportErrorOnceOnVariantFailures · function · L304-L338 — func TestRawHTTPDesyncProbeNotifiesTransportErrorOnceOnVariantFailures(t *testing.T)
- TestRawHTTPIgnoresPlaceholderSiblingModes · function · L340-L362 — func TestRawHTTPIgnoresPlaceholderSiblingModes(t *testing.T)
