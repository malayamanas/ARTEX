# agent/history_reads_test.go

- historyTask · function · L17-L28 — func historyTask(t *testing.T, d *db.DB, name string, sources ...int64) (*db.Task, *db.ExplorationStore, *ToolSet)
- historyFact · function · L30-L37 — func historyFact(t *testing.T, store *db.ExplorationStore, summary, detail string) int64
- idList · function · L39-L49 — func idList(v any) []int64
- readNodes · function · L51-L55 — func readNodes(t *testing.T, tools *ToolSet, in map[string]any) map[string]any
- TestNodeDetailReadsSeveralNodes · function · L59-L114 — func TestNodeDetailReadsSeveralNodes(t *testing.T)
- TestNodeDetailWithOneIDIsUnchanged · function · L117-L140 — func TestNodeDetailWithOneIDIsUnchanged(t *testing.T)
- TestNodeDetailBatchIsBounded · function · L144-L187 — func TestNodeDetailBatchIsBounded(t *testing.T)
- TestWorkerTraceDetailsShareOneBound · function · L191-L245 — func TestWorkerTraceDetailsShareOneBound(t *testing.T)
- TestStepDetailsAreMeasuredInTheResult · function · L249-L266 — func TestStepDetailsAreMeasuredInTheResult(t *testing.T)
- TestFairShareKeepsShortItemsWhole · function · L268-L290 — func TestFairShareKeepsShortItemsWhole(t *testing.T)
- TestStoredHistoryToolsAreUpgraded · function · L295-L357 — func TestStoredHistoryToolsAreUpgraded(t *testing.T)
- TestPlannerIsToldToBatchReads · function · L361-L382 — func TestPlannerIsToldToBatchReads(t *testing.T)
