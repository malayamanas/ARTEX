# agent/tools_digest.go

- digestMemberEntry · method · L22-L28 — func (t *ToolSet) digestMemberEntry(store *db.ExplorationStore, id int64) map[string]any
- coldDigestsRecent · function · L37-L73 — func coldDigestsRecent(store *db.ExplorationStore, cap int) (shown []map[string]any, moreIDs []int64)
- dg · struct · L42-L46 — dg
- hiddenMembersFor · function · L81-L91 — func hiddenMembersFor(store *db.ExplorationStore) func(int64) bool
- resolveDigest · method · L96-L107 — func (t *ToolSet) resolveDigest(id int64) (*db.Node, *db.ExplorationStore, int64)
- expandDigest · method · L112-L157 — func (t *ToolSet) expandDigest() actool.CoreTool
