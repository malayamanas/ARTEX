# traffic/replay_captured.go

- ReplayCaptured · method · L19-L86 — func (t *Traffic) ReplayCaptured(ctx context.Context, method, rawURL, owner string, since time.Time) (bool, error)
- replayOriginMatches · function · L88-L99 — func replayOriginMatches(got, want *url.URL) bool
- effectivePort · function · L101-L116 — func effectivePort(scheme, port string) string
- replayPath · function · L118-L123 — func replayPath(u *url.URL) string
