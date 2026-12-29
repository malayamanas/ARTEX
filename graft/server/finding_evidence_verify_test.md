# server/finding_evidence_verify_test.go

- stageSyntheticBody · function · L25-L37 — func stageSyntheticBody(t *testing.T, stage string, body []byte) string
- syntheticBinding · function · L39-L52 — func syntheticBinding(t *testing.T, stage string, findingID, bindingID int64, reqHead, respHead string, req, resp []byte) db.FindingTrafficBinding
- syntheticExport · function · L54-L75 — func syntheticExport(t *testing.T, mutate func(findings []*db.DBFinding)) string
- rebuildExport · function · L79-L140 — func rebuildExport(t *testing.T, src, suffix string, data []byte) string
- fileSHA256 · function · L142-L150 — func fileSHA256(t *testing.T, path string) string
- TestFindingsZipVerifiesOffline · function · L152-L202 — func TestFindingsZipVerifiesOffline(t *testing.T)
- TestExportVerifierSnapshotIdentityMatchesDB · function · L206-L245 — func TestExportVerifierSnapshotIdentityMatchesDB(t *testing.T)
