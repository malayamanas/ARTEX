# agent/finding_chains_test.go

- classFinding · function · L16-L18 — func classFinding(t *testing.T, id int64, class, summary string) *db.Node
- clueFact · function · L20-L26 — func clueFact(t *testing.T, id int64, summary string, over map[string]any) *db.Node
- grantOf · function · L28-L30 — func grantOf(t *testing.T, id int64, status, verb, host string) *db.Node
- chainOf · function · L32-L39 — func chainOf(chains []UnlockedChain, id string) *UnlockedChain
- TestFindingTablesAreConsistent · function · L43-L83 — func TestFindingTablesAreConsistent(t *testing.T)
- TestFindingPowerOf · function · L85-L147 — func TestFindingPowerOf(t *testing.T)
- TestFindingClassLeads · function · L151-L179 — func TestFindingClassLeads(t *testing.T)
- TestVerifiedCluesLead · function · L181-L206 — func TestVerifiedCluesLead(t *testing.T)
- TestPathFromAFindingWithoutGrant · function · L208-L274 — func TestPathFromAFindingWithoutGrant(t *testing.T)
- TestFindingPairs · function · L276-L337 — func TestFindingPairs(t *testing.T)
- TestChainIDsIn · function · L339-L355 — func TestChainIDsIn(t *testing.T)
- TestSteeredIntentClosesItsChain · function · L359-L397 — func TestSteeredIntentClosesItsChain(t *testing.T)
- TestSteerWorkAttachesTheChain · function · L401-L483 — func TestSteerWorkAttachesTheChain(t *testing.T)
- TestHeadlessRendererChainAndCapabilityProjection · function · L485-L534 — func TestHeadlessRendererChainAndCapabilityProjection(t *testing.T)
