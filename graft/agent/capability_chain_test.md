# agent/capability_chain_test.go

- noneClosed · function · L16-L16 — func noneClosed(string, []int64) bool
- pathKinds · function · L18-L24 — func pathKinds(path []capabilityHop) []string
- ref · function · L26-L28 — func ref(id int64, verb, object string) capRef
- TestCapabilityVocabularyIsConsistent · function · L32-L66 — func TestCapabilityVocabularyIsConsistent(t *testing.T)
- TestCapabilityPath · function · L68-L108 — func TestCapabilityPath(t *testing.T)
- TestCapabilityPathInUnlockedChains · function · L112-L146 — func TestCapabilityPathInUnlockedChains(t *testing.T)
- TestChainWithAGrantIsNotClosedNegative · function · L149-L161 — func TestChainWithAGrantIsNotClosedNegative(t *testing.T)
- TestCapabilitiesAreFramedInThePlannerOverview · function · L165-L180 — func TestCapabilitiesAreFramedInThePlannerOverview(t *testing.T)
- TestWorkerIsToldToGrantAndPlannerIsNot · function · L182-L192 — func TestWorkerIsToldToGrantAndPlannerIsNot(t *testing.T)
- grantReply · struct · L194-L200 — grantReply
- heldCapabilities · function · L202-L215 — func heldCapabilities(t *testing.T, s *db.ExplorationStore) map[int64]capabilityPayload
- TestReportFindingRecordsItsGrants · function · L219-L296 — func TestReportFindingRecordsItsGrants(t *testing.T)
- TestRecordFactGrantsFollowItsProvenance · function · L300-L333 — func TestRecordFactGrantsFollowItsProvenance(t *testing.T)
- TestChainAdvancesFromGrantToGrant · function · L337-L394 — func TestChainAdvancesFromGrantToGrant(t *testing.T)
- TestProveGoalValidatesCapabilityProvingNode · function · L399-L460 — func TestProveGoalValidatesCapabilityProvingNode(t *testing.T)
- TestClosedNegativeIgnoresUnverifiedCapabilityGrant · function · L464-L500 — func TestClosedNegativeIgnoresUnverifiedCapabilityGrant(t *testing.T)
- TestFindDuplicateHeldCapability · function · L502-L535 — func TestFindDuplicateHeldCapability(t *testing.T)
