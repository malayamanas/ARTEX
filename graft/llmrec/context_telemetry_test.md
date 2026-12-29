# llmrec/context_telemetry_test.go

- syntheticTelemetryProvider · struct · L18-L22 — syntheticTelemetryProvider
- Stream · method · L24-L46 — func (p syntheticTelemetryProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L48-L53 — func (p syntheticTelemetryProvider) Complete(context.Context, llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestMeasureContextExactSizesAndBoundaryModes · function · L55-L199 — func TestMeasureContextExactSizesAndBoundaryModes(t *testing.T)
- TestContextTelemetryFlagOffAndOnPostgres · function · L201-L372 — func TestContextTelemetryFlagOffAndOnPostgres(t *testing.T)
- containsSubstr · function · L374-L381 — func containsSubstr(s, sub string) bool
