# server/tool_usage_otel_test.go

- captureToolSpans · function · L23-L40 — func captureToolSpans(t *testing.T) *tracetest.InMemoryExporter
- toolSpanAttrs · function · L42-L48 — func toolSpanAttrs(s tracetest.SpanStub) map[attribute.Key]attribute.Value
- onlyToolSpan · function · L50-L57 — func onlyToolSpan(t *testing.T, exporter *tracetest.InMemoryExporter) tracetest.SpanStub
- TestMeterToolEmitsExecuteToolSpan · function · L59-L106 — func TestMeterToolEmitsExecuteToolSpan(t *testing.T)
- TestMeterToolSpanContentOnlyWhenOptedIn · function · L108-L130 — func TestMeterToolSpanContentOnlyWhenOptedIn(t *testing.T)
- TestMeterToolSpanMarksToolErrorResult · function · L132-L156 — func TestMeterToolSpanMarksToolErrorResult(t *testing.T)
- TestMeterToolSpanMarksReturnedErrorWithoutContent · function · L158-L186 — func TestMeterToolSpanMarksReturnedErrorWithoutContent(t *testing.T)
- TestMeterToolSpanCancelledErrorType · function · L188-L206 — func TestMeterToolSpanCancelledErrorType(t *testing.T)
- TestMeterToolSpanWithoutRecorder · function · L208-L232 — func TestMeterToolSpanWithoutRecorder(t *testing.T)
- TestMeterToolUnwrappedWhenTelemetryOffAndNoRecorder · function · L234-L246 — func TestMeterToolUnwrappedWhenTelemetryOffAndNoRecorder(t *testing.T)
- TestMeterToolSpanPanicClosesSpanWithoutLeakingPanicText · function · L248-L301 — func TestMeterToolSpanPanicClosesSpanWithoutLeakingPanicText(t *testing.T)
