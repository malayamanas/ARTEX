# traffic/observer.go

- Observed · struct · L24-L46 — Observed
- SetObserver · method · L55-L61 — func (t *Traffic) SetObserver(fn func(Observed))
- AddObserver · method · L68-L75 — func (t *Traffic) AddObserver(fn func(Observed))
- AddTransportObserver · method · L80-L87 — func (t *Traffic) AddTransportObserver(fn func(Observed))
- ObserveTransportError · method · L92-L94 — func (t *Traffic) ObserveTransportError(taskID, method, rawURL string)
- ObserveTransportFailure · method · L100-L131 — func (t *Traffic) ObserveTransportFailure(taskID, method, rawURL string, status int, source, eventID string, at time.Time)
- canonicalURLHostPort · function · L136-L161 — func canonicalURLHostPort(u *url.URL) string
- requestPhaseRewritten · function · L163-L170 — func requestPhaseRewritten(lines []rewrite.TraceLine) bool
- indexOOB · method · L172-L189 — func (t *Traffic) indexOOB(taskID, id string, rq requestView)
- observeWithGen · method · L191-L193 — func (t *Traffic) observeWithGen(id, taskID string, rq requestView, rs responseView, lines []rewrite.TraceLine, durationMs int64, causalGen uint64)
- observeForIntent · method · L197-L241 — func (t *Traffic) observeForIntent(id, taskID string, intentID int64, rq requestView, rs responseView, lines []rewrite.TraceLine, durationMs int64, causalGen uint64)
- reqHeaderClone · function · L243-L248 — func reqHeaderClone(h http.Header) http.Header
- respHeaderClone · function · L250-L255 — func respHeaderClone(h http.Header) http.Header
- observedBody · function · L258-L261 — func observedBody(header http.Header, body []byte) []byte
- observedBodyWithTruncation · function · L263-L274 — func observedBodyWithTruncation(header http.Header, body []byte) ([]byte, bool)
