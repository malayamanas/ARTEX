# agent/finding_chains.go

- findingPower · struct · L16-L32 — findingPower
- exposedRe · function · L41-L43 — func exposedRe(thing string) *regexp.Regexp
- findingPair · struct · L97-L103 — findingPair
- rule · method · L118-L118 — func (p findingPower) rule() string
- says · method · L136-L158 — func (p findingPower) says(text string) bool
- findingPowerByClass · function · L161-L168 — func findingPowerByClass(class string) *findingPower
- findingPowerOf · function · L173-L202 — func findingPowerOf(vulnClass, summary string) *findingPower
- cluePowerOf · function · L205-L212 — func cluePowerOf(text string) *findingPower
- classedNode · struct · L215-L219 — classedNode
- projectedCapabilities · function · L223-L237 — func projectedCapabilities(nodes []classedNode, want string, granted func(verb string, n classedNode) bool) []capRef
- projectedPathChain · function · L241-L249 — func projectedPathChain(r capRef, start classedNode, path []capabilityHop) UnlockedChain
- findingLeads · function · L253-L278 — func findingLeads(nodes []classedNode, onPath map[int64]bool, skip func(n classedNode) bool) []UnlockedChain
- key · struct · L254-L254 — key
- pairLeads · function · L282-L323 — func pairLeads(nodes []classedNode, skip func(p findingPair, host string, since int64) bool) []UnlockedChain
- chainIDsIn · function · L339-L351 — func chainIDsIn(message string) []string
- steeredSince · function · L356-L366 — func steeredSince(in *db.Node, id string) (int64, bool)
- intentCarriesChain · function · L370-L373 — func intentCarriesChain(in *db.Node, id string) bool
