# server/task_llm_rotation_test.go

- TestLLMProfilePinRoundTrip · function · L18-L28 — func TestLLMProfilePinRoundTrip(t *testing.T)
- TestRotationConcurrentProvidersAndPrecedence · function · L32-L159 — func TestRotationConcurrentProvidersAndPrecedence(t *testing.T)
- TestRotationConcurrentDispatchAndUpdates · function · L161-L196 — func TestRotationConcurrentDispatchAndUpdates(t *testing.T)
- TestNextRotatedProfileRoundRobin · function · L198-L214 — func TestNextRotatedProfileRoundRobin(t *testing.T)
- pinCapture · struct · L216-L219 — pinCapture
- pinCaptureProvider · struct · L221-L224 — pinCaptureProvider
- record · method · L226-L231 — func (p *pinCaptureProvider) record(ctx context.Context)
- Stream · method · L233-L244 — func (p *pinCaptureProvider) Stream(ctx context.Context, _ llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L246-L249 — func (p *pinCaptureProvider) Complete(ctx context.Context, _ llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestIntentWorkContextRotatesWithCachedExecCtx · function · L254-L308 — func TestIntentWorkContextRotatesWithCachedExecCtx(t *testing.T)
- TestRunIntentRotatesPinnedProfileWithCachedExecCtx · function · L314-L394 — func TestRunIntentRotatesPinnedProfileWithCachedExecCtx(t *testing.T)
