# agent/auth_select_test.go

- TestAuthSelect · function · L14-L45 — func TestAuthSelect(t *testing.T)
- TestAuthenticatedFact · function · L47-L78 — func TestAuthenticatedFact(t *testing.T)
- recordedFact · function · L81-L83 — func recordedFact(summary string) map[string]any
- recentFactIDs · function · L87-L93 — func recentFactIDs(ov map[string]any) (ids []int64, left any)
- TestAFloodOfFactsPushesNoRecordedOneOut · function · L97-L121 — func TestAFloodOfFactsPushesNoRecordedOneOut(t *testing.T)
- TestGateConstantsTakeNoPlaceOfAFact · function · L125-L146 — func TestGateConstantsTakeNoPlaceOfAFact(t *testing.T)
- TestRecordedFactsOutliveTheFactWindow · function · L150-L173 — func TestRecordedFactsOutliveTheFactWindow(t *testing.T)
- TestAFinishedChainStaysClosedBehindTheFactWindow · function · L177-L216 — func TestAFinishedChainStaysClosedBehindTheFactWindow(t *testing.T)
- TestUnverifiedFactsOpenFewChains · function · L220-L279 — func TestUnverifiedFactsOpenFewChains(t *testing.T)
- noSweeps · function · L281-L281 — func noSweeps(int) []UnlockedChain
- TestStagnationKnowsTheChainsWithoutAPlace · function · L285-L314 — func TestStagnationKnowsTheChainsWithoutAPlace(t *testing.T)
- TestUnverifiedChainsKeepTheirPriority · function · L317-L333 — func TestUnverifiedChainsKeepTheirPriority(t *testing.T)
- TestAgentHintsPushNoOperatorHintOut · function · L337-L354 — func TestAgentHintsPushNoOperatorHintOut(t *testing.T)
- TestCompactionKeepsTheRecordedFactOfAnEndpoint · function · L359-L390 — func TestCompactionKeepsTheRecordedFactOfAnEndpoint(t *testing.T)
