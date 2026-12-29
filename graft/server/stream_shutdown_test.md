# server/stream_shutdown_test.go

- shutdownWithOpenStream · function · L23-L49 — func shutdownWithOpenStream(t *testing.T, s *Server, stop context.CancelFunc, h http.HandlerFunc, target string) error
- TestOpenStreamsDoNotBlockShutdown · function · L54-L72 — func TestOpenStreamsDoNotBlockShutdown(t *testing.T)
- TestStalledStreamDoesNotBlockShutdown · function · L76-L88 — func TestStalledStreamDoesNotBlockShutdown(t *testing.T)
- TestOpenActivityStreamDoesNotBlockShutdown · function · L90-L109 — func TestOpenActivityStreamDoesNotBlockShutdown(t *testing.T)
- TestBlockedReplayQueryDoesNotBlockShutdown · function · L112-L146 — func TestBlockedReplayQueryDoesNotBlockShutdown(t *testing.T)
- runningSideQuestion · function · L149-L165 — func runningSideQuestion(t *testing.T, m *Manager) string
- TestBlockedSideQueryDoesNotBlockShutdown · function · L169-L219 — func TestBlockedSideQueryDoesNotBlockShutdown(t *testing.T)
- TestBlockedSessionCheckEndsWithServer · function · L224-L226 — func TestBlockedSessionCheckEndsWithServer(t *testing.T)
- TestBlockedSessionCheckEndsWithClient · function · L229-L231 — func TestBlockedSessionCheckEndsWithClient(t *testing.T)
- testBlockedSessionCheckEnds · function · L235-L312 — func testBlockedSessionCheckEnds(t *testing.T, end func(stop, leave context.CancelFunc))
- TestSessionCheckAfterServerStop · function · L316-L340 — func TestSessionCheckAfterServerStop(t *testing.T)
- replayWriter · struct · L344-L348 — replayWriter
- Write · method · L350-L358 — func (w *replayWriter) Write(b []byte) (int, error)
- FlushError · method · L360-L365 — func (w *replayWriter) FlushError() error
- TestActivityReplayStopsEarly · function · L369-L426 — func TestActivityReplayStopsEarly(t *testing.T)
