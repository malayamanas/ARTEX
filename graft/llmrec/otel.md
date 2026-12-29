# llmrec/otel.go

- WithFormat · method · L20-L23 — func (r *Recorder) WithFormat(f llm.Format) *Recorder
- startSpan · method · L29-L53 — func (r *Recorder) startSpan(ctx context.Context, session, taskID, worker string) (context.Context, trace.Span)
- captureContent · function · L57-L59 — func captureContent(span trace.Span) bool
- captureReasoning · function · L64-L66 — func captureReasoning(span trace.Span) bool
- endCompleteSpan · method · L70-L79 — func (r *Recorder) endCompleteSpan(span trace.Span, msg llm.Message, stopReason string, usage llm.Usage, err error)
- endSpan · method · L86-L119 — func (r *Recorder) endSpan(span trace.Span, usage llm.Usage, stopReason, text, thinking string, err error)
- errorType · function · L122-L131 — func errorType(err error) string
