# agent/session_header_test.go

- fakeRT · struct · L14-L14 — fakeRT
- RoundTrip · method · L16-L23 — func (f *fakeRT) RoundTrip(req *http.Request) (*http.Response, error)
- newReq · function · L25-L28 — func newReq(ctx context.Context) *http.Request
- TestSessionHeaderInjectedFromContext · function · L30-L40 — func TestSessionHeaderInjectedFromContext(t *testing.T)
- TestSessionHeaderSkippedWhenKeyEmpty · function · L42-L54 — func TestSessionHeaderSkippedWhenKeyEmpty(t *testing.T)
- TestSessionHeaderSkippedWhenNoSessionID · function · L56-L66 — func TestSessionHeaderSkippedWhenNoSessionID(t *testing.T)
