# llmrec/context_telemetry.go

- ContextTelemetryEnabled · function · L25-L31 — func ContextTelemetryEnabled() bool
- ContextMetrics · struct · L36-L47 — ContextMetrics
- MeasureContext · function · L68-L118 — func MeasureContext(req llm.CompletionRequest) ContextMetrics
- joinedSegmentBytes · function · L124-L139 — func joinedSegmentBytes(segs []string) int64
- recordContext · method · L143-L171 — func (r *Recorder) recordContext(taskID, worker string, m ContextMetrics, usage llm.Usage, status string)
