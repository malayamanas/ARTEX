# server/log_history_test.go

- logHistoryDB · function · L20-L42 — func logHistoryDB(t *testing.T) *db.DB
- TestLogsHistoryPaging · function · L44-L85 — func TestLogsHistoryPaging(t *testing.T)
- TestLogsHistoryBlockedQuery · function · L87-L121 — func TestLogsHistoryBlockedQuery(t *testing.T)
- TestLogsHistoryDatabaseError · function · L123-L132 — func TestLogsHistoryDatabaseError(t *testing.T)
- checkLogHistoryError · function · L134-L143 — func checkLogHistoryError(t *testing.T, rec *httptest.ResponseRecorder, status int, message string)
- TestLogSinkRestoreShortHistory · function · L145-L156 — func TestLogSinkRestoreShortHistory(t *testing.T)
- TestLogSinkRestorePreservesStartupCursor · function · L158-L174 — func TestLogSinkRestorePreservesStartupCursor(t *testing.T)
- TestLogSinkRestoreAfterWrap · function · L176-L187 — func TestLogSinkRestoreAfterWrap(t *testing.T)
