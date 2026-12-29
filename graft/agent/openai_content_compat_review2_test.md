# agent/openai_content_compat_review2_test.go

- readOpenAIContentResponse · function · L11-L29 — func readOpenAIContentResponse(t *testing.T, req *http.Request, resp *http.Response) string
- openAIContentTestRequest · function · L31-L41 — func openAIContentTestRequest(t *testing.T, accept string) *http.Request
- TestOpenAIContentCompatNonStreamingIgnoresSSEResponseType · function · L43-L56 — func TestOpenAIContentCompatNonStreamingIgnoresSSEResponseType(t *testing.T)
- TestOpenAIContentCompatNonOKStatusIsNotNormalized · function · L58-L70 — func TestOpenAIContentCompatNonOKStatusIsNotNormalized(t *testing.T)
- TestOpenAIContentCompatMalformedChunksStayUnchanged · function · L72-L89 — func TestOpenAIContentCompatMalformedChunksStayUnchanged(t *testing.T)
- TestOpenAIContentCompatSSELimits · function · L91-L132 — func TestOpenAIContentCompatSSELimits(t *testing.T)
- TestOpenAIContentCompatSplitSSEDataLines · function · L134-L173 — func TestOpenAIContentCompatSplitSSEDataLines(t *testing.T)
