# server/finding_traffic_test.go

- trafficEvidenceServer · function · L26-L75 — func trafficEvidenceServer(t *testing.T) (*Server, *db.RecordedFinding, func(string, string, string) *httptest.ResponseRecorder)
- findingTaskID · function · L77-L87 — func findingTaskID(t *testing.T, s *Server, findingID int64) int64
- seedServerEvidenceFlow · function · L89-L103 — func seedServerEvidenceFlow(t *testing.T, s *Server, taskID int64, id string, body []byte)
- TestFindingTrafficToolUpgradePreservesCustomization · function · L105-L166 — func TestFindingTrafficToolUpgradePreservesCustomization(t *testing.T)
- TestFindingTrafficAPIAndExport · function · L168-L289 — func TestFindingTrafficAPIAndExport(t *testing.T)
- TestFindingTrafficArchiveV3RoundTripAndRetry · function · L291-L402 — func TestFindingTrafficArchiveV3RoundTripAndRetry(t *testing.T)
- TestFindingTrafficFailedReportDoesNotTrigger · function · L404-L431 — func TestFindingTrafficFailedReportDoesNotTrigger(t *testing.T)
- TestFindingTrafficUTF8SegmentsAndInheritedWrites · function · L433-L520 — func TestFindingTrafficUTF8SegmentsAndInheritedWrites(t *testing.T)
- TestFindingsZipLongNonASCIINameStaysUTF8 · function · L522-L536 — func TestFindingsZipLongNonASCIINameStaysUTF8(t *testing.T)
- TestScopedFindingRecorderTrafficScopeForTask · function · L538-L578 — func TestScopedFindingRecorderTrafficScopeForTask(t *testing.T)
