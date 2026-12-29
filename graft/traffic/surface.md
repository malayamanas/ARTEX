# traffic/surface.go

- SurfaceRoute · struct · L30-L43 — SurfaceRoute
- SurfaceSummary · struct · L46-L55 — SurfaceSummary
- surfaceAcc · struct · L57-L67 — surfaceAcc
- Surface · method · L72-L74 — func (t *Traffic) Surface(ctx context.Context, host string, limit int) (SurfaceSummary, error)
- SurfaceForTasks · method · L77-L79 — func (t *Traffic) SurfaceForTasks(ctx context.Context, host string, limit int, taskIDs []int64) (SurfaceSummary, error)
- surface · method · L81-L272 — func (t *Traffic) surface(ctx context.Context, host string, limit int, taskIDs []int64) (SurfaceSummary, error)
- routeKey · struct · L113-L116 — routeKey
- shortContentType · function · L274-L277 — func shortContentType(raw string) string
- addParamName · function · L279-L291 — func addParamName(dst map[string]bool, name string)
- extractQueryParamNames · function · L293-L302 — func extractQueryParamNames(rawURL string, dst map[string]bool)
- extractBodyParamNames · function · L304-L319 — func extractBodyParamNames(contentType string, body []byte, dst map[string]bool)
- sortedInts · function · L321-L331 — func sortedInts(m map[int]bool) []int
- sortedCappedStrings · function · L333-L346 — func sortedCappedStrings(m map[string]bool, capN int) []string
- surfaceTool · method · L348-L390 — func (t *Traffic) surfaceTool(scope TaskScope) actool.CoreTool
