# agent/capture_usage_test.go

- captureUsageProvider · struct · L14-L16 — captureUsageProvider
- Stream · method · L18-L20 — func (p captureUsageProvider) Stream(ctx context.Context, _ llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L22-L31 — func (p captureUsageProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestCaptureRunPersistsUsageOnProviderFailure · function · L33-L57 — func TestCaptureRunPersistsUsageOnProviderFailure(t *testing.T)
- TestCaptureRunPersistsUsageOnCancellation · function · L59-L92 — func TestCaptureRunPersistsUsageOnCancellation(t *testing.T)
- assertCapturedResultUsage · function · L94-L112 — func assertCapturedResultUsage(t *testing.T, activities []db.Activity, input, output, read, write int)
