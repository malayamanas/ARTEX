# agent/openai_content_compat.go

- openAIContentCompatTransport · struct · L31-L33 — openAIContentCompatTransport
- RoundTrip · method · L35-L69 — func (t openAIContentCompatTransport) RoundTrip(req *http.Request) (*http.Response, error)
- openAIContentJSONBody · struct · L75-L81 — openAIContentJSONBody
- load · method · L83-L103 — func (b *openAIContentJSONBody) load()
- Read · method · L105-L113 — func (b *openAIContentJSONBody) Read(p []byte) (int, error)
- Close · method · L115-L117 — func (b *openAIContentJSONBody) Close() error
- normalizeOpenAIContentJSON · function · L124-L180 — func normalizeOpenAIContentJSON(raw []byte, container string) ([]byte, bool)
- openAIContentArrayText · function · L187-L236 — func openAIContentArrayText(raw json.RawMessage) (string, bool)
- transformOpenAISSEDataLines · function · L242-L286 — func transformOpenAISSEDataLines(lines [][]byte) []byte
- openAIContentSSEBody · struct · L294-L303 — openAIContentSSEBody
- newOpenAIContentSSEBody · function · L305-L312 — func newOpenAIContentSSEBody(rc io.ReadCloser) *openAIContentSSEBody
- readLine · method · L314-L339 — func (b *openAIContentSSEBody) readLine() ([]byte, error)
- flushDataLines · method · L341-L359 — func (b *openAIContentSSEBody) flushDataLines() ([]byte, error)
- openAIStreamError · function · L364-L397 — func openAIStreamError(event []byte) error
- Read · method · L399-L458 — func (b *openAIContentSSEBody) Read(p []byte) (int, error)
- Close · method · L460-L462 — func (b *openAIContentSSEBody) Close() error
