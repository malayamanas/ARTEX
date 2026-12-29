# agent/coldgraph_test.go

- intent · function · L12-L12 — func intent(id int64, state string) cgNode
- fact · function · L13-L13 — func fact(id int64) cgNode
- yields · function · L14-L14 — func yields(from, to int64) cgEdge
- derived · function · L15-L15 — func derived(from, to int64) cgEdge
- ptr · function · L17-L17 — func ptr(v int64) *int64
- TestHotCold_AnyLiveBranchKeepsChainHot · function · L22-L40 — func TestHotCold_AnyLiveBranchKeepsChainHot(t *testing.T)
- TestHotCold_WholeChainFoldsWhenAllSettled · function · L43-L62 — func TestHotCold_WholeChainFoldsWhenAllSettled(t *testing.T)
- TestDebounce_RecentlyCooledNotEligible · function · L65-L79 — func TestDebounce_RecentlyCooledNotEligible(t *testing.T)
- TestGrouping_SharedParentRescuesFlatFanout · function · L87-L123 — func TestGrouping_SharedParentRescuesFlatFanout(t *testing.T)
- TestGrouping_LoneColdChildStaysSingleton · function · L126-L136 — func TestGrouping_LoneColdChildStaysSingleton(t *testing.T)
- TestSignature_StableAndVersionSensitive · function · L140-L158 — func TestSignature_StableAndVersionSensitive(t *testing.T)
- TestStampOps · function · L161-L178 — func TestStampOps(t *testing.T)
- coldComponent · function · L180-L202 — func coldComponent(n int, shape string) (*coldGraph, map[int64]bool)
- TestGrouping_BoundedComponents · function · L204-L241 — func TestGrouping_BoundedComponents(t *testing.T)
- TestGrouping_SplitKeepsPrefixChunksWhenComponentGrows · function · L243-L277 — func TestGrouping_SplitKeepsPrefixChunksWhenComponentGrows(t *testing.T)
- TestGrouping_DreamerRelationFoldsNothing · function · L282-L331 — func TestGrouping_DreamerRelationFoldsNothing(t *testing.T)
