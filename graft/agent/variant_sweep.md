# agent/variant_sweep.go

- sweepRoute · struct · L30-L35 — sweepRoute
- isVariantSweepRule · function · L38-L42 — func isVariantSweepRule(rule string) bool
- collectSweepRoutes · function · L45-L59 — func collectSweepRoutes(as *db.AssetStore, taskID int64) []sweepRoute
- sweepRoutesOf · function · L61-L88 — func sweepRoutesOf(assets []*db.Asset) []sweepRoute
- sweptFinding · struct · L91-L96 — sweptFinding
- sweptFindingOf · function · L101-L133 — func sweptFindingOf(n *db.Node) (sweptFinding, bool)
- sweptPlaces · function · L136-L156 — func sweptPlaces(text, host string) (routes, params []string)
- kinship · method · L160-L180 — func (r sweepRoute) kinship(routes, params []string) int
- isSweepClass · function · L183-L194 — func isSweepClass(class, words, text string) bool
- sweepTested · function · L198-L218 — func sweepTested(facts []*db.Node, host, class, words string) map[string]bool
- sweptSince · method · L222-L236 — func (h chainHistory) sweptSince(c UnlockedChain, open []*db.Node) bool
- variantSweeps · function · L242-L295 — func variantSweeps(facts, findings, open []*db.Node, history chainHistory, room int, recorded func() []sweepRoute) []UnlockedChain
- key · struct · L246-L246 — key
- nodeID · function · L297-L302 — func nodeID(n *db.Node) int64
- sweepSiblings · function · L307-L339 — func sweepSiblings(routes []sweepRoute, facts []*db.Node, group []sweptFinding) (names []string, tested bool)
