# agent/finding_workflow.go

- SetFindingTrafficBindingEnabled · function · L32-L36 — func SetFindingTrafficBindingEnabled(f func() bool)
- FindingTrafficBindingEnabled · function · L39-L43 — func FindingTrafficBindingEnabled() func() bool
- findingTrafficBindingEnabled · function · L45-L48 — func findingTrafficBindingEnabled() bool
- SetTrafficCaptureEnabled · function · L57-L61 — func SetTrafficCaptureEnabled(f func() bool)
- TrafficCaptureEnabled · function · L64-L68 — func TrafficCaptureEnabled() func() bool
- trafficCaptureExplicitlyOff · function · L70-L73 — func trafficCaptureExplicitlyOff() bool
- trafficCaptureOffToolNote · function · L80-L92 — func trafficCaptureOffToolNote(toolName string, captureOff bool) string
- findingBindingOffToolNote · function · L108-L119 — func findingBindingOffToolNote(toolName string) string
- isReporterForbiddenTool · function · L137-L139 — func isReporterForbiddenTool(agentKey, toolName string) bool
- findingWorkflowTools · function · L144-L236 — func findingWorkflowTools(agentKey string, tools []actool.CoreTool) ([]actool.CoreTool, string)
- stripTrafficParameters · function · L238-L256 — func stripTrafficParameters(schema map[string]any)
- HintTrafficSchema · function · L259-L261 — func HintTrafficSchema() map[string]any
- findingRefsFromHint · method · L269-L287 — func (t *ToolSet) findingRefsFromHint(hintID int64, explicit []db.TrafficRef) ([]db.TrafficRef, error)
- runToolFilterKey · struct · L294-L294 — runToolFilterKey
- WithRunToolFilter · function · L299-L301 — func WithRunToolFilter(ctx context.Context, filter func([]actool.CoreTool) []actool.CoreTool) context.Context
- filterRunTools · function · L303-L308 — func filterRunTools(ctx context.Context, tools []actool.CoreTool) []actool.CoreTool
- FindingRunsInBrowser · function · L314-L317 — func FindingRunsInBrowser(vulnClass, summary string) bool
