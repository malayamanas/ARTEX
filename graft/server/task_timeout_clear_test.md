# server/task_timeout_clear_test.go

- isolateTimeoutTestDB · function · L32-L58 — func isolateTimeoutTestDB(t *testing.T)
- newTimeoutTestHarness · function · L60-L89 — func newTimeoutTestHarness(t *testing.T) (*Manager, *Server, http.Handler, string)
- doDeleteTimeout · function · L91-L97 — func doDeleteTimeout(h http.Handler, tok, id string) *httptest.ResponseRecorder
- doExtendTimeout · function · L99-L106 — func doExtendTimeout(h http.Handler, tok, id, body string) *httptest.ResponseRecorder
- countRemovedActivities · function · L108-L121 — func countRemovedActivities(t *testing.T, task *Task) int
- waitForPGLockWaiter · function · L123-L140 — func waitForPGLockWaiter(t *testing.T, pg *db.DB, queryLike string)
- TestClearTaskTimeoutHTTPHandler · function · L142-L226 — func TestClearTaskTimeoutHTTPHandler(t *testing.T)
- TestTaskTimeoutClearDuringSettle · function · L228-L462 — func TestTaskTimeoutClearDuringSettle(t *testing.T)
- TestTaskTimeoutClearConcurrentExtend · function · L464-L533 — func TestTaskTimeoutClearConcurrentExtend(t *testing.T)
- TestTaskTimeoutClearConcurrentTerminalStatus · function · L535-L658 — func TestTaskTimeoutClearConcurrentTerminalStatus(t *testing.T)
- TestTaskTimeoutClearConcurrentDoubleDelete · function · L660-L717 — func TestTaskTimeoutClearConcurrentDoubleDelete(t *testing.T)
