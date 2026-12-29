# traffic/external.go

- ExternalExchange · struct · L20-L28 — ExternalExchange
- RecordExternal · method · L34-L80 — func (t *Traffic) RecordExternal(e ExternalExchange) error
- insertExchange · method · L85-L135 — func (t *Traffic) insertExchange(id string, ts int64, host, method, urlTemplate, rawURL string, status int, contentType string, reqLen, respLen int, reqHead string, reqB storedBody, respHead string, respB storedBody) error
- validateExternalHeaders · function · L137-L150 — func validateExternalHeaders(h map[string]string) error
- toHeaderMap · function · L154-L168 — func toHeaderMap(flat map[string]string) map[string][]string
- externalContentType · function · L170-L188 — func externalContentType(headers map[string]string) string
