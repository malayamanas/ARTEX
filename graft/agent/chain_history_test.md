# agent/chain_history_test.go

- historyFinding · function · L20-L22 — func historyFinding(t *testing.T, id int64, class string) *db.Node
- historyIntent · function · L24-L26 — func historyIntent(t *testing.T, id int64, state, summary string) *db.Node
- chainIDs · function · L28-L34 — func chainIDs(chains []UnlockedChain) []string
- TestChainClosedNegativeIsNotOfferedAgain · function · L38-L81 — func TestChainClosedNegativeIsNotOfferedAgain(t *testing.T)
- TestClosedChainsDoNotUseUpTheCap · function · L84-L102 — func TestClosedChainsDoNotUseUpTheCap(t *testing.T)
- TestIntentNamesChainAsAWhole · function · L104-L133 — func TestIntentNamesChainAsAWhole(t *testing.T)
- bridgeCapability · function · L135-L140 — func bridgeCapability(t *testing.T, id int64, status, holder, verb, object string) *db.Node
- TestCapabilityBridgeOffersTheRelevantCapabilities · function · L144-L167 — func TestCapabilityBridgeOffersTheRelevantCapabilities(t *testing.T)
- TestCapabilityBridgeIsMutedOnlyByAnIntentThatSeeksIt · function · L169-L198 — func TestCapabilityBridgeIsMutedOnlyByAnIntentThatSeeksIt(t *testing.T)
- TestCapabilityBridgeStopsOnceSettled · function · L202-L228 — func TestCapabilityBridgeStopsOnceSettled(t *testing.T)
- TestPlannerIsToldWhatUnlockedChainsIs · function · L232-L259 — func TestPlannerIsToldWhatUnlockedChainsIs(t *testing.T)
- TestOverviewRetiresAChainClosedNegative · function · L263-L303 — func TestOverviewRetiresAChainClosedNegative(t *testing.T)
