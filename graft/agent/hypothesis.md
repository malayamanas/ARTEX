# agent/hypothesis.go

- hypothesisPayload · struct · L13-L21 — hypothesisPayload
- isHypothesisNode · function · L23-L39 — func isHypothesisNode(n *db.Node) (hypothesisPayload, bool)
- upsertHypothesis · method · L41-L137 — func (t *ToolSet) upsertHypothesis() actool.CoreTool
- updateHypothesisNode · method · L139-L144 — func (t *ToolSet) updateHypothesisNode(id int64, p hypothesisPayload, status string) error
- checkClosedHypothesis · method · L146-L192 — func (t *ToolSet) checkClosedHypothesis(it intentItem) (func(), error)
- hypothesisOverview · method · L194-L222 — func (t *ToolSet) hypothesisOverview() (openList, closedList []map[string]any)
