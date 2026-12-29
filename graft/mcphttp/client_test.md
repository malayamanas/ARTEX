# mcphttp/client_test.go

- newLocalMCPServer · function · L24-L30 — func newLocalMCPServer(t *testing.T, handler http.Handler) *httptest.Server
- delayedCallTransport · struct · L34-L34 — delayedCallTransport
- RoundTrip · method · L36-L54 — func (d delayedCallTransport) RoundTrip(r *http.Request) (*http.Response, error)
- TestStreamableClientRequestTimeout · function · L56-L113 — func TestStreamableClientRequestTimeout(t *testing.T)
- initRequest · struct · L116-L118 — initRequest
- recordRequest · function · L120-L128 — func recordRequest(r *http.Request) (rpcRequest, initRequest)
- TestStreamableClientProtocolVersions · function · L134-L191 — func TestStreamableClientProtocolVersions(t *testing.T)
- TestStreamableClientHostOverrideAcrossSession · function · L193-L256 — func TestStreamableClientHostOverrideAcrossSession(t *testing.T)
- observed · struct · L194-L198 — observed
- TestStreamableClientVersionRejectionForms · function · L262-L336 — func TestStreamableClientVersionRejectionForms(t *testing.T)
- TestDecodeRPCCapsBody · function · L338-L347 — func TestDecodeRPCCapsBody(t *testing.T)
- TestParseSSECapsPayload · function · L349-L361 — func TestParseSSECapsPayload(t *testing.T)
- TestStreamableClientSSEContentType · function · L363-L392 — func TestStreamableClientSSEContentType(t *testing.T)
- TestWrappedMCPToolSanitizesUntrustedOutputAndErrors · function · L394-L611 — func TestWrappedMCPToolSanitizesUntrustedOutputAndErrors(t *testing.T)
- toolResponse · struct · L395-L399 — toolResponse
