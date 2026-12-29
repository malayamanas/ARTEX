# agent/history_reads.go

- batchIDs · function · L28-L42 — func batchIDs(requested []int64, limit int) (ids, omitted []int64)
- nodeDetails · method · L47-L106 — func (t *ToolSet) nodeDetails(ctx context.Context, requested []int64) (actool.Result, error)
- wholeNodes · function · L111-L127 — func wholeNodes(nodes []*db.Node, keepFirst bool) (out []json.RawMessage, omitted []int64, err error)
- shortenStepDetails · function · L133-L151 — func shortenStepDetails(steps []map[string]any) (cut []int64)
- fairShare · function · L155-L164 — func fairShare(sizes []int, budget int) int
- jsonLen · function · L168-L171 — func jsonLen(s string) int
- headWithin · function · L175-L179 — func headWithin(s string, limit int) string
- nodeDetailSchema · function · L189-L194 — func nodeDetailSchema() map[string]any
- repairNodeDetailSchema · function · L198-L206 — func repairNodeDetailSchema(stored map[string]any) map[string]any
- repairWorkerTraceSchema · function · L216-L230 — func repairWorkerTraceSchema(stored map[string]any) map[string]any
