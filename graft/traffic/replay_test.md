# traffic/replay_test.go

- echoed · struct · L18-L29 — echoed
- echoHandler · function · L31-L40 — func echoHandler(w http.ResponseWriter, r *http.Request)
- replayBody · function · L43-L54 — func replayBody(t *testing.T, res ReplayResult) echoed
- recordedExchanges · function · L56-L63 — func recordedExchanges(t *testing.T, tr *Traffic, method, url string) int
- TestReplayThroughProxy · function · L65-L107 — func TestReplayThroughProxy(t *testing.T)
- TestReplayDropsHopByHopHeaders · function · L109-L139 — func TestReplayDropsHopByHopHeaders(t *testing.T)
- TestReplayDoesNotFollowRedirects · function · L141-L159 — func TestReplayDoesNotFollowRedirects(t *testing.T)
- TestReplayTruncatesLargeResponse · function · L161-L175 — func TestReplayTruncatesLargeResponse(t *testing.T)
- TestReplayTimeoutIsRecognizable · function · L177-L193 — func TestReplayTimeoutIsRecognizable(t *testing.T)
- TestReplayPassthroughHostIsNotIntercepted · function · L198-L214 — func TestReplayPassthroughHostIsNotIntercepted(t *testing.T)
- TestReplayRejectsInvalidRequests · function · L217-L250 — func TestReplayRejectsInvalidRequests(t *testing.T)
- TestReplayRecordedHelper · function · L253-L273 — func TestReplayRecordedHelper(t *testing.T)
