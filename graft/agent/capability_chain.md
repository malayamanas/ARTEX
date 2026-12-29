# agent/capability_chain.go

- capabilityHop · struct · L45-L45 — capabilityHop
- scoped · method · L95-L97 — func (h capabilityHop) scoped() bool
- capabilityKind · function · L100-L108 — func capabilityKind(verb string) string
- capabilityHost · function · L110-L112 — func capabilityHost(c capabilityPayload) string
- hostName · method · L114-L114 — func (r capRef) hostName() string
- capabilityPathID · function · L117-L119 — func capabilityPathID(required int64, hop capabilityHop) string
- capabilityPath · function · L125-L127 — func capabilityPath(r capRef, held []capRef, closed func(id string, evidence []int64) bool) (capRef, []capabilityHop)
- scopedCapabilityPath · function · L131-L133 — func scopedCapabilityPath(r capRef, held []capRef, closed func(id string, evidence []int64) bool) (capRef, []capabilityHop)
- searchCapabilityPath · function · L135-L192 — func searchCapabilityPath(r capRef, held []capRef, closed func(id string, evidence []int64) bool, elsewhere bool) (capRef, []capabilityHop)
- place · struct · L140-L143 — place
- step · struct · L144-L148 — step
- capabilityPathChain · function · L196-L215 — func capabilityPathChain(r, start capRef, path []capabilityHop) UnlockedChain
- capabilityGrant · struct · L219-L223 — capabilityGrant
- capabilityGrantsSchema · function · L225-L241 — func capabilityGrantsSchema() map[string]any
- clipRunes · function · L243-L249 — func clipRunes(s string, limit int) string
- grantCapabilities · method · L255-L327 — func (t *ToolSet) grantCapabilities(grants []capabilityGrant, proof, intent int64, verified bool, evidence string, anchors []int64) []map[string]any
- grantFromFact · method · L332-L354 — func (t *ToolSet) grantFromFact(grants []capabilityGrant, factID, intent int64) []map[string]any
