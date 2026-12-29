# agent/auth_select.go

- authSelect · function · L40-L61 — func authSelect[T any](items []T, authenticated func(T) bool, total, secondary int) []T
- authenticatedFact · function · L67-L74 — func authenticatedFact(n *db.Node) bool
- authenticatedEntry · function · L77-L88 — func authenticatedEntry(p map[string]any) bool
- opensUnverified · function · L92-L99 — func opensUnverified(n *db.Node) bool
- selectUnlockedChains · function · L105-L119 — func selectUnlockedChains(facts, findings, active []*db.Node, creds []map[string]any, history chainHistory, sweeps func(room int) []UnlockedChain) (shown, all []UnlockedChain)
- olderRecordedFacts · method · L123-L132 — func (t *ToolSet) olderRecordedFacts(window []*db.Node) []*db.Node
- withClosingFacts · method · L140-L164 — func (t *ToolSet) withClosingFacts(facts []*db.Node, history chainHistory) []*db.Node
