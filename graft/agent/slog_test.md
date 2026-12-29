# agent/slog_test.go

- recordCaptureHandler · struct · L13-L16 — recordCaptureHandler
- Enabled · method · L18-L18 — func (h *recordCaptureHandler) Enabled(context.Context, slog.Level) bool
- Handle · method · L20-L25 — func (h *recordCaptureHandler) Handle(_ context.Context, r slog.Record) error
- WithAttrs · method · L27-L27 — func (h *recordCaptureHandler) WithAttrs([]slog.Attr) slog.Handler
- WithGroup · method · L28-L28 — func (h *recordCaptureHandler) WithGroup(string) slog.Handler
- snapshot · method · L30-L36 — func (h *recordCaptureHandler) snapshot() []slog.Record
- TestSlogPreservesTagsAndLevels · function · L38-L69 — func TestSlogPreservesTagsAndLevels(t *testing.T)
