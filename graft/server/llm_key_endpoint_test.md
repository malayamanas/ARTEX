# server/llm_key_endpoint_test.go

- TestSameLLMEndpoint · function · L16-L34 — func TestSameLLMEndpoint(t *testing.T)
- keyRecorder · function · L37-L48 — func keyRecorder(t *testing.T) (*httptest.Server, *atomic.Int32, *atomic.Value)
- postJSON · function · L50-L60 — func postJSON(t *testing.T, h http.HandlerFunc, path string, body map[string]any) map[string]any
- TestLLMTestGlobalKeyOnlyForGlobalEndpoint · function · L63-L82 — func TestLLMTestGlobalKeyOnlyForGlobalEndpoint(t *testing.T)
- TestLLMTestValidatesUserAgent · function · L87-L120 — func TestLLMTestValidatesUserAgent(t *testing.T)
- TestStoredProfileKeyOnlyForStoredEndpoint · function · L124-L166 — func TestStoredProfileKeyOnlyForStoredEndpoint(t *testing.T)
