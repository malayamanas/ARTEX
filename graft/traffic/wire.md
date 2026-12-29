# traffic/wire.go

- WireExchange · struct · L20-L45 — WireExchange
- RecordWireExchange · method · L50-L185 — func (t *Traffic) RecordWireExchange(w WireExchange) (string, error)
- wireChunked · function · L188-L198 — func wireChunked(header http.Header) bool
- wireBodyView · function · L202-L207 — func wireBodyView(header http.Header, body []byte) []byte
- dechunkBodyPrefix · function · L211-L263 — func dechunkBodyPrefix(body []byte, limit int) []byte
- wireIndexText · function · L267-L278 — func wireIndexText(contentType string, header http.Header, view []byte) string
- rawHeadHeader · function · L280-L287 — func rawHeadHeader(head []byte) http.Header
- rawRequestMethod · function · L290-L297 — func rawRequestMethod(head []byte) string
- rawResponseStatus · function · L300-L309 — func rawResponseStatus(head []byte) int
- rawContentType · function · L311-L319 — func rawContentType(head []byte) string
- firstRawLine · function · L322-L329 — func firstRawLine(raw []byte) string
- parseRawHeadLines · function · L333-L361 — func parseRawHeadLines(raw []byte) (string, []WireRawHeader)
- WireRawHeader · struct · L364-L366 — WireRawHeader
- wireObserverViews · function · L371-L404 — func wireObserverViews(u *url.URL, method, reqHead string, reqBody []byte, respHead string, status int, respBody []byte) (requestView, responseView, bool)
