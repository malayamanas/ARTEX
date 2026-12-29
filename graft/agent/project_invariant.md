# agent/project_invariant.go

- projectInvariantSchema · function · L31-L36 — func projectInvariantSchema() map[string]any
- checkProjectInvariant · function · L39-L44 — func checkProjectInvariant(kind string) error
- ownFactSubtype · function · L48-L52 — func ownFactSubtype(p map[string]any) bool
- projectInvariant · struct · L54-L59 — projectInvariant
- projectInvariants · method · L64-L74 — func (t *ToolSet) projectInvariants() []projectInvariant
- selectProjectInvariants · function · L76-L117 — func selectProjectInvariants(nodes []*db.Node) []projectInvariant
- withoutProjectInvariants · function · L121-L128 — func withoutProjectInvariants(facts []*db.Node, given []projectInvariant, refs map[int64]bool) []*db.Node
