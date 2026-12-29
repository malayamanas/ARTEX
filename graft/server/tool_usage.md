# server/tool_usage.go

- toolUsageRecorder · interface · L15-L17 — toolUsageRecorder
- meteredTool · struct · L22-L28 — meteredTool
- meterTool · function · L30-L37 — func meterTool(t actool.CoreTool, recorder toolUsageRecorder, toolKey, agentKey string, ri agent.RunInfo) actool.CoreTool
- AcceptsRawInput · method · L42-L45 — func (m *meteredTool) AcceptsRawInput() bool
- Call · method · L47-L75 — func (m *meteredTool) Call(ctx context.Context, input json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
