# server/tool_usage_otel.go

- startToolSpan · method · L26-L56 — func (m *meteredTool) startToolSpan(ctx context.Context, tc *actool.ToolContext) (context.Context, trace.Span)
- endToolSpan · function · L61-L80 — func endToolSpan(span trace.Span, input json.RawMessage, res actool.Result, err error)
- endToolSpanPanic · function · L87-L96 — func endToolSpanPanic(span trace.Span)
- toolErrorType · function · L100-L111 — func toolErrorType(res actool.Result, err error) string
- toolUseID · function · L113-L118 — func toolUseID(tc *actool.ToolContext) string
- positiveID · function · L120-L125 — func positiveID(id int64) string
