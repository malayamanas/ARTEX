# traffic/replay.go

- registerReplayNonce · function · L50-L63 — func registerReplayNonce() (string, error)
- deleteReplayNonce · function · L65-L69 — func deleteReplayNonce(nonce string)
- consumeReplayNonce · function · L71-L82 — func consumeReplayNonce(nonce string) bool
- replayNonceCount · function · L84-L89 — func replayNonceCount() int
- ReplayHeader · struct · L99-L102 — ReplayHeader
- ReplayRequest · struct · L105-L111 — ReplayRequest
- ReplayResult · struct · L114-L124 — ReplayResult
- replayRecorded · method · L145-L150 — func (t *Traffic) replayRecorded(scheme, host string) bool
- replayInvalid · function · L152-L154 — func replayInvalid(format string, args ...any) error
- Replay · method · L164-L308 — func (t *Traffic) Replay(ctx context.Context, req ReplayRequest) (ReplayResult, error)
- replayClient · method · L314-L343 — func (t *Traffic) replayClient() (*http.Client, func(), error)
