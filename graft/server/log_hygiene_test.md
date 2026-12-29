# server/log_hygiene_test.go

- lockedBuffer · struct · L19-L22 — lockedBuffer
- Write · method · L24-L28 — func (l *lockedBuffer) Write(p []byte) (int, error)
- String · method · L30-L34 — func (l *lockedBuffer) String() string
- captureLogSink · function · L40-L52 — func captureLogSink(t *testing.T) (sink *logSinkT, passthrough *lockedBuffer)
- sinkText · function · L55-L63 — func sinkText(s *logSinkT) string
- TestSetupTokenStaysOutOfLogSink · function · L67-L99 — func TestSetupTokenStaysOutOfLogSink(t *testing.T)
- TestGlobalProxyCredentialsStayOutOfLogsAndMCPRow · function · L104-L187 — func TestGlobalProxyCredentialsStayOutOfLogsAndMCPRow(t *testing.T)
- TestInvalidStoredGlobalProxyIsLoggedWithoutCredentials · function · L191-L240 — func TestInvalidStoredGlobalProxyIsLoggedWithoutCredentials(t *testing.T)
- TestProxyWithoutCredentials · function · L242-L259 — func TestProxyWithoutCredentials(t *testing.T)
- TestMaskURLCredentials · function · L261-L281 — func TestMaskURLCredentials(t *testing.T)
- TestLogSinkMasksURLCredentials · function · L284-L292 — func TestLogSinkMasksURLCredentials(t *testing.T)
- TestLogsHistoryMasksCredentialsInOldRows · function · L296-L322 — func TestLogsHistoryMasksCredentialsInOldRows(t *testing.T)
