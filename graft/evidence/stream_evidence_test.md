# evidence/stream_evidence_test.go

- streamFrame · struct · L27-L33 — streamFrame
- seedStream · function · L37-L68 — func seedStream(t *testing.T, s *Store, taskID int64, id, contentType, respHead, reqBody string, ended bool, frames ...streamFrame)
- addFrames · function · L70-L82 — func addFrames(t *testing.T, s *Store, id string, seq int, frames ...streamFrame)
- bodyOf · function · L84-L96 — func bodyOf(t *testing.T, s *Store, snap db.TrafficEvidenceSnapshot, side string) string
- captureStore · function · L99-L108 — func captureStore(t *testing.T) *Store
- prepareOne · function · L110-L120 — func prepareOne(t *testing.T, s *Store, id string) (db.TrafficEvidenceSnapshot, error)
- TestFinishedStreamsBindWithTheirMessages · function · L124-L185 — func TestFinishedStreamsBindWithTheirMessages(t *testing.T)
- TestOpenStreamBindsWhatItHoldsSoFar · function · L190-L213 — func TestOpenStreamBindsWhatItHoldsSoFar(t *testing.T)
- TestStreamSnapshotKeepsTheRecordedHead · function · L217-L228 — func TestStreamSnapshotKeepsTheRecordedHead(t *testing.T)
- TestStreamWithALostMessageBlobIsNotBound · function · L230-L255 — func TestStreamWithALostMessageBlobIsNotBound(t *testing.T)
- TestSnapshotsWithoutMessagesAreUnchanged · function · L260-L297 — func TestSnapshotsWithoutMessagesAreUnchanged(t *testing.T)
