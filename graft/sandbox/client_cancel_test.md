# sandbox/client_cancel_test.go

- TestClientCancellationIsNotRunnerUnavailable · function · L14-L51 — func TestClientCancellationIsNotRunnerUnavailable(t *testing.T)
- cancelTestTransport · type · L53-L53 — cancelTestTransport func(*http.Request) (*http.Response, error)
- RoundTrip · method · L55-L55 — func (f cancelTestTransport) RoundTrip(r *http.Request) (*http.Response, error)
- failedRunnerBody · struct · L57-L57 — failedRunnerBody
- Read · method · L59-L59 — func (failedRunnerBody) Read([]byte) (int, error)
- Close · method · L60-L60 — func (failedRunnerBody) Close() error
- TestClientRetryWaitCancellationIsNotRunnerUnavailable · function · L64-L75 — func TestClientRetryWaitCancellationIsNotRunnerUnavailable(t *testing.T)
- TestClientLiveContextFailuresRemainUnavailable · function · L77-L96 — func TestClientLiveContextFailuresRemainUnavailable(t *testing.T)
