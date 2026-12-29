# agent/wiretools_waf_test.go

- agentWAFServer · struct · L19-L26 — agentWAFServer
- startAgentWAFServer · function · L28-L72 — func startAgentWAFServer(t *testing.T, keyword string) *agentWAFServer
- count · method · L74-L78 — func (s *agentWAFServer) count() int
- TestRawHTTPWAFDifferentialRecordsAllExchangesAndReportsBypass · function · L80-L157 — func TestRawHTTPWAFDifferentialRecordsAllExchangesAndReportsBypass(t *testing.T)
- TestRawHTTPWAFDifferentialRefusesOutOfScopeTarget · function · L159-L186 — func TestRawHTTPWAFDifferentialRefusesOutOfScopeTarget(t *testing.T)
- TestRawHTTPWAFDifferentialRejectsDifferentAuthoritiesBeforeSending · function · L188-L217 — func TestRawHTTPWAFDifferentialRejectsDifferentAuthoritiesBeforeSending(t *testing.T)
- TestWAFDifferentialCoverageAndVerifiedScopes · function · L219-L253 — func TestWAFDifferentialCoverageAndVerifiedScopes(t *testing.T)
- TestWAFDifferentialCoverageIgnoresIgnoredNestedModes · function · L255-L291 — func TestWAFDifferentialCoverageIgnoresIgnoredNestedModes(t *testing.T)
- TestRawHTTPWAFDifferentialRejectsNestedCalibrationModes · function · L293-L312 — func TestRawHTTPWAFDifferentialRejectsNestedCalibrationModes(t *testing.T)
- TestWAFDifferentialSchemaAndWorkerGuidance · function · L314-L342 — func TestWAFDifferentialSchemaAndWorkerGuidance(t *testing.T)
- failingWAFRecorder · struct · L344-L348 — failingWAFRecorder
- RecordWireExchange · method · L350-L358 — func (f *failingWAFRecorder) RecordWireExchange(traffic.WireExchange) (string, error)
- TestRawHTTPWAFDifferentialMarksRecordingFailure · function · L360-L396 — func TestRawHTTPWAFDifferentialMarksRecordingFailure(t *testing.T)
