# server/intercept_review_test.go

- reviewCaptureProvider · struct · L15-L15 — reviewCaptureProvider
- Stream · method · L17-L22 — func (p *reviewCaptureProvider) Stream(_ context.Context, request llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L23-L25 — func (p *reviewCaptureProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestReviewCompletionSendsCurrentCallWithoutHistory · function · L28-L76 — func TestReviewCompletionSendsCurrentCallWithoutHistory(t *testing.T)
