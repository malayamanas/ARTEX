# intercept/target_rendered.go

- GateRenderedURL · function · L36-L47 — func GateRenderedURL(ctx context.Context, toolName, rawURL string, alsoAs ...string) TargetResult
- GateRenderedCommand · function · L58-L72 — func GateRenderedCommand(ctx context.Context, toolName, command string, readings ...string) TargetResult
- renderedScope · function · L74-L77 — func renderedScope(ctx context.Context) (TargetScope, bool)
- renderedInput · function · L81-L84 — func renderedInput(field, value string) []byte
- gateRendered · function · L91-L121 — func gateRendered(ctx context.Context, scope TargetScope, toolName string, input []byte, targets []Target, urls []string, workerCommand bool) TargetResult
- undeterminedTarget · function · L125-L137 — func undeterminedTarget(ctx context.Context, scope TargetScope, toolName string, input []byte, reason string) TargetResult
- urlTarget · function · L141-L161 — func urlTarget(raw string) (Target, error)
