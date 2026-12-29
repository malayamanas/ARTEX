# server/task_egress_test.go

- newEgressTestServer · function · L17-L22 — func newEgressTestServer(dir string) *Server
- writeEgressLog · function · L24-L34 — func writeEgressLog(t *testing.T, dir, taskID string, lines []string) string
- egressLine · function · L36-L38 — func egressLine(i int) string
- callTaskEgress · function · L40-L46 — func callTaskEgress(s *Server, id string) *httptest.ResponseRecorder
- decodeTaskEgress · function · L48-L64 — func decodeTaskEgress(t *testing.T, rec *httptest.ResponseRecorder) taskEgressResponse
- TestTaskEgressNoScope · function · L66-L87 — func TestTaskEgressNoScope(t *testing.T)
- TestTaskEgressScopeErrorGeneric · function · L92-L106 — func TestTaskEgressScopeErrorGeneric(t *testing.T)
- TestTaskEgressEntries · function · L108-L136 — func TestTaskEgressEntries(t *testing.T)
- TestTaskEgressTruncatesTail · function · L138-L160 — func TestTaskEgressTruncatesTail(t *testing.T)
- TestTaskEgressRejectsSymlink · function · L162-L182 — func TestTaskEgressRejectsSymlink(t *testing.T)
- TestTaskEgressCanonicalTaskID · function · L184-L193 — func TestTaskEgressCanonicalTaskID(t *testing.T)
- TestTaskEgressBadID · function · L195-L202 — func TestTaskEgressBadID(t *testing.T)
- TestTaskEgressUnknownTask · function · L204-L208 — func TestTaskEgressUnknownTask(t *testing.T)
