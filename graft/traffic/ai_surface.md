# traffic/ai_surface.go

- AISurfaceEndpoint · struct · L30-L40 — AISurfaceEndpoint
- AISurfaceReport · struct · L44-L54 — AISurfaceReport
- AISurface · method · L90-L92 — func (t *Traffic) AISurface(ctx context.Context, host string, limit int) (AISurfaceReport, error)
- AISurfaceForTasks · method · L95-L97 — func (t *Traffic) AISurfaceForTasks(ctx context.Context, host string, limit int, taskIDs []int64) (AISurfaceReport, error)
- aiSurface · method · L99-L293 — func (t *Traffic) aiSurface(ctx context.Context, host string, limit int, taskIDs []int64) (AISurfaceReport, error)
- routeKey · struct · L122-L122 — routeKey
- routeAcc · struct · L123-L134 — routeAcc
- aiMarks · struct · L296-L300 — aiMarks
- classifyAIExchange · function · L304-L439 — func classifyAIExchange(rawPath, ctype string, reqHeaders, respHeaders []HARHeader, reqBody, decodedResp []byte, observedModels, observedTools map[string]bool) aiMarks
- parseJSONObject · function · L441-L451 — func parseJSONObject(raw []byte) (map[string]any, bool)
- firstObjectHas · function · L456-L468 — func firstObjectHas(v any, keys ...string) bool
- pathHasWord · function · L472-L481 — func pathHasWord(lowerPath string, words ...string) bool
- isLikelyLLMModel · function · L483-L491 — func isLikelyLLMModel(m string) bool
- sanitizeShortToken · function · L493-L499 — func sanitizeShortToken(s string) string
- collectToolNames · function · L501-L520 — func collectToolNames(items []any, out map[string]bool)
- buildAITestVectors · function · L527-L552 — func buildAITestVectors(cats map[string]bool) []string
- aiSurfaceTool · method · L554-L597 — func (t *Traffic) aiSurfaceTool(scope TaskScope) actool.CoreTool
