# agent/cancelcause.go

- AbortCause · struct · L11-L15 — AbortCause
- Error · method · L17-L17 — func (c *AbortCause) Error() string
- cause · function · L19-L21 — func cause(code, short, text string) *AbortCause
- Causef · function · L24-L26 — func Causef(code, short, format string, args ...any) *AbortCause
- AbortReason · function · L83-L102 — func AbortReason(ctx context.Context) (code, short, text string, ok bool)
