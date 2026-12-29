# agent/toolcatalog.go

- ToolSeed · struct · L27-L32 — ToolSeed
- builtinToolsByAgent · function · L48-L69 — func builtinToolsByAgent() map[string][]actool.CoreTool
- BuiltinToolSeeds · function · L89-L126 — func BuiltinToolSeeds() []ToolSeed
- acc · struct · L93-L96 — acc
- ToolResolveFunc · type · L135-L135 — ToolResolveFunc func(ctx context.Context, agentKey string, tools []actool.CoreTool) []actool.CoreTool
- SetToolResolve · function · L144-L148 — func SetToolResolve(f ToolResolveFunc)
- ToolResolve · function · L151-L155 — func ToolResolve() ToolResolveFunc
- DecorateTool · function · L161-L194 — func DecorateTool(t actool.CoreTool, desc string, schema map[string]any) actool.CoreTool
- overriddenTool · struct · L199-L203 — overriddenTool
- Description · method · L205-L205 — func (o *overriddenTool) Description() string
- InputSchema · method · L206-L206 — func (o *overriddenTool) InputSchema() map[string]any
- AcceptsRawInput · method · L211-L214 — func (o *overriddenTool) AcceptsRawInput() bool
- Call · method · L216-L218 — func (o *overriddenTool) Call(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
- injectDefaults · method · L224-L256 — func (o *overriddenTool) injectDefaults(in json.RawMessage) json.RawMessage
- scalarDefaults · function · L261-L284 — func scalarDefaults(schema map[string]any) map[string]json.RawMessage
- isEmptyJSON · function · L286-L289 — func isEmptyJSON(raw json.RawMessage) bool
