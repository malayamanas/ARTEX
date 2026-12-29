# egress/checkpoint_test.go

- TestDetectBotCheckpoint · function · L12-L53 — func TestDetectBotCheckpoint(t *testing.T)
- TestDetectBotCheckpointOtherStatuses · function · L55-L68 — func TestDetectBotCheckpointOtherStatuses(t *testing.T)
- checkpointTestBody · struct · L70-L73 — checkpointTestBody
- Read · method · L75-L80 — func (b *checkpointTestBody) Read(p []byte) (int, error)
- Close · method · L82-L82 — func (b *checkpointTestBody) Close() error
- checkpointTestTransport · type · L84-L84 — checkpointTestTransport func(*http.Request) (*http.Response, error)
- RoundTrip · method · L86-L86 — func (f checkpointTestTransport) RoundTrip(r *http.Request) (*http.Response, error)
- TestCheckpointHeadersSkipBodyAndReleaseSlots · function · L88-L110 — func TestCheckpointHeadersSkipBodyAndReleaseSlots(t *testing.T)
- TestCheckpointPeekBoundedAndPreservesBody · function · L112-L131 — func TestCheckpointPeekBoundedAndPreservesBody(t *testing.T)
- checkpointReadError · struct · L133-L133 — checkpointReadError
- Read · method · L135-L135 — func (r checkpointReadError) Read([]byte) (int, error)
- TestCheckpointPeekPreservesReadError · function · L137-L152 — func TestCheckpointPeekPreservesReadError(t *testing.T)
