# server/slog_triage_test.go

- triageSlogCapture · struct · L11-L14 — triageSlogCapture
- Enabled · method · L16-L16 — func (h *triageSlogCapture) Enabled(context.Context, slog.Level) bool
- Handle · method · L17-L22 — func (h *triageSlogCapture) Handle(_ context.Context, r slog.Record) error
- WithAttrs · method · L23-L23 — func (h *triageSlogCapture) WithAttrs([]slog.Attr) slog.Handler
- WithGroup · method · L24-L24 — func (h *triageSlogCapture) WithGroup(string) slog.Handler
- TestTriageRefusedBaseURLLogsSlogWarn · function · L26-L47 — func TestTriageRefusedBaseURLLogsSlogWarn(t *testing.T)
