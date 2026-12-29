# agent/failloop.go

- FailLoopError · struct · L24-L27 — FailLoopError
- Error · method · L29-L32 — func (e *FailLoopError) Error() string
- Is · method · L34-L34 — func (e *FailLoopError) Is(target error) bool
- failLoopGuardKey · struct · L36-L36 — failLoopGuardKey
- WithFailLoopGuard · function · L44-L46 — func WithFailLoopGuard(ctx context.Context) context.Context
- failLoopGuardFromContext · function · L48-L51 — func failLoopGuardFromContext(ctx context.Context) bool
- failLoopRepeatThreshold · function · L58-L60 — func failLoopRepeatThreshold() int
- failCall · struct · L62-L65 — failCall
- failLoopDetector · struct · L78-L81 — failLoopDetector
- newFailLoopDetector · function · L83-L85 — func newFailLoopDetector() *failLoopDetector
- onToolUse · method · L87-L93 — func (d *failLoopDetector) onToolUse(toolUseID, toolName, inputJSON string)
- onToolResult · method · L99-L133 — func (d *failLoopDetector) onToolResult(toolUseID, output string, isError bool) *FailLoopError
- canonicalToolInput · function · L140-L150 — func canonicalToolInput(inputJSON string) string
