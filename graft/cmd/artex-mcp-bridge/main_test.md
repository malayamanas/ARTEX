# cmd/artex-mcp-bridge/main_test.go

- fixtureTool · struct · L16-L19 — fixtureTool
- Name · method · L21-L21 — func (fixtureTool) Name() string
- Description · method · L22-L22 — func (fixtureTool) Description() string
- InputSchema · method · L23-L23 — func (fixtureTool) InputSchema() map[string]any
- Call · method · L24-L26 — func (f fixtureTool) Call(ctx context.Context, _ json.RawMessage, _ *actool.ToolContext) (actool.Result, error)
- TestBridgeRequestsAndSessionReset · function · L28-L82 — func TestBridgeRequestsAndSessionReset(t *testing.T)
- TestBridgeGateTimeoutReturnsStructuredErrorWithoutReset · function · L84-L128 — func TestBridgeGateTimeoutReturnsStructuredErrorWithoutReset(t *testing.T)
