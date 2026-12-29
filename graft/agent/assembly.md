# agent/assembly.go

- DeferredInfo · struct · L20-L30 — DeferredInfo
- ToolAugmentFunc · type · L40-L40 — ToolAugmentFunc func(ctx context.Context, agentKey string) (extra []actool.CoreTool, def DeferredInfo, cleanup func())
- SetToolAugment · function · L50-L54 — func SetToolAugment(f ToolAugmentFunc)
- ToolAugment · function · L57-L61 — func ToolAugment() ToolAugmentFunc
- AugmentTools · function · L66-L102 — func AugmentTools(ctx context.Context, agentKey string, base []actool.CoreTool) ([]actool.CoreTool, DeferredInfo, func())
- guardPanic · function · L112-L112 — func guardPanic(t actool.CoreTool) actool.CoreTool
- guardedTool · struct · L114-L114 — guardedTool
- AcceptsRawInput · method · L119-L122 — func (g *guardedTool) AcceptsRawInput() bool
- Call · method · L124-L135 — func (g *guardedTool) Call(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (res actool.Result, err error)
