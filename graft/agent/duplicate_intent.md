# agent/duplicate_intent.go

- isInFlightIntentState · function · L15-L22 — func isInFlightIntentState(state string) bool
- intentPayloadAssets · function · L27-L56 — func intentPayloadAssets(n *db.Node) []int64
- intentPayloadSummary · function · L58-L65 — func intentPayloadSummary(n *db.Node) string
- sharesAny · function · L67-L78 — func sharesAny(a, b []int64) bool
- findDuplicateIntent · function · L90-L115 — func findDuplicateIntent(summary string, assets, parents []int64, existing []*db.Node, parentsOf map[int64][]int64) *db.Node
- checkDuplicateIntent · method · L122-L158 — func (t *ToolSet) checkDuplicateIntent(it intentItem) error
