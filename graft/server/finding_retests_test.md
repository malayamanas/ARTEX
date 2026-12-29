# server/finding_retests_test.go

- retestProvider · struct · L24-L26 — retestProvider
- Complete · method · L28-L30 — func (p retestProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L31-L35 — func (p retestProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- newRetestServer · function · L37-L75 — func newRetestServer(t *testing.T) (*Server, int64)
- setRetestProvider · function · L77-L80 — func setRetestProvider(s *Server, p retestProvider)
- retestRequest · function · L82-L88 — func retestRequest(handler http.HandlerFunc, method string, id int64, body string) *httptest.ResponseRecorder
- waitRetestIdle · function · L90-L103 — func waitRetestIdle(t *testing.T, s *Server)
- TestRetestActiveStatusLifecycle · function · L105-L160 — func TestRetestActiveStatusLifecycle(t *testing.T)
- TestRetestHTTPThroughConversationAndTools · function · L162-L223 — func TestRetestHTTPThroughConversationAndTools(t *testing.T)
- TestRetestStopsFailuresAndNoVerdict · function · L225-L264 — func TestRetestStopsFailuresAndNoVerdict(t *testing.T)
- TestRetestFixedUpdatesFindingThroughConversation · function · L266-L289 — func TestRetestFixedUpdatesFindingThroughConversation(t *testing.T)
- TestRetestValidationSeedingAndScope · function · L291-L332 — func TestRetestValidationSeedingAndScope(t *testing.T)
- TestRetestRecordsEquivalentNegativeControl · function · L334-L396 — func TestRetestRecordsEquivalentNegativeControl(t *testing.T)
