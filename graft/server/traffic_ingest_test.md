# server/traffic_ingest_test.go

- ingestServer · function · L20-L49 — func ingestServer(t *testing.T) (*Server, func(method, path, body string) *httptest.ResponseRecorder)
- TestTrafficIngestFlow · function · L51-L102 — func TestTrafficIngestFlow(t *testing.T)
- TestTrafficIngestRequiresAuth · function · L104-L112 — func TestTrafficIngestRequiresAuth(t *testing.T)
- TestTruncateBodyKeepsValidUTF8 · function · L114-L124 — func TestTruncateBodyKeepsValidUTF8(t *testing.T)
- TestIngestRejectsPanelOriginAndSessionToken · function · L126-L239 — func TestIngestRejectsPanelOriginAndSessionToken(t *testing.T)
