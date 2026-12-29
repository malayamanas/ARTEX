# agent/openai_content_compat_review_test.go

- TestOpenAIContentCompatStreamJSONContentType · function · L19-L66 — func TestOpenAIContentCompatStreamJSONContentType(t *testing.T)
- openAIContentErrorBody · struct · L68-L68 — openAIContentErrorBody
- Read · method · L70-L70 — func (openAIContentErrorBody) Read([]byte) (int, error)
- Close · method · L71-L71 — func (openAIContentErrorBody) Close() error
- openAIContentRoundTripFunc · type · L73-L73 — openAIContentRoundTripFunc func(*http.Request) (*http.Response, error)
- RoundTrip · method · L75-L77 — func (f openAIContentRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error)
- TestOpenAIContentCompatReadErrorStaysOnBody · function · L81-L107 — func TestOpenAIContentCompatReadErrorStaysOnBody(t *testing.T)
- TestOpenAIContentJSONBodyLimit · function · L109-L123 — func TestOpenAIContentJSONBodyLimit(t *testing.T)
