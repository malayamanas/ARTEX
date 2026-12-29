# agent/chain_perceptor_test.go

- makeTestNode · function · L13-L20 — func makeTestNode(t *testing.T, id int64, kind, state string, payload map[string]any) *db.Node
- TestPerceiveUnlockedChainsSymbolicRulesAndSuppression · function · L22-L100 — func TestPerceiveUnlockedChainsSymbolicRulesAndSuppression(t *testing.T)
- TestUnlockedChainsFramedInDataEnvelope · function · L102-L121 — func TestUnlockedChainsFramedInDataEnvelope(t *testing.T)
- TestDetectInfoGainStagnationRespectsBlindProbeProgress · function · L123-L198 — func TestDetectInfoGainStagnationRespectsBlindProbeProgress(t *testing.T)
- TestPerceiveUnlockedChainsMatchesWholeWords · function · L200-L256 — func TestPerceiveUnlockedChainsMatchesWholeWords(t *testing.T)
- makeHostDoneIntents · function · L258-L267 — func makeHostDoneIntents(t *testing.T, startID int64, baseURL string, count int) []*db.Node
- TestDetectInfoGainStagnationRespectsBlindspotsChainsAndActiveIntents · function · L269-L388 — func TestDetectInfoGainStagnationRespectsBlindspotsChainsAndActiveIntents(t *testing.T)
- TestChainPerceptorFiltersNonObservationSubtypesStatesAndUntrustedSources · function · L390-L458 — func TestChainPerceptorFiltersNonObservationSubtypesStatesAndUntrustedSources(t *testing.T)
- TestIsAlreadyOpenWholeWordsAndRule1IteratesReqCaps · function · L460-L530 — func TestIsAlreadyOpenWholeWordsAndRule1IteratesReqCaps(t *testing.T)
- TestClassifyFindingVulnClassPrioritizesVulnClassAndIgnoresNegatedRCE · function · L532-L581 — func TestClassifyFindingVulnClassPrioritizesVulnClassAndIgnoresNegatedRCE(t *testing.T)
- TestHostExtractionFallbacksAndHostlessIsolation · function · L583-L678 — func TestHostExtractionFallbacksAndHostlessIsolation(t *testing.T)
- TestGraphOverviewOmitsPlannerDirectivesForWorkers · function · L680-L721 — func TestGraphOverviewOmitsPlannerDirectivesForWorkers(t *testing.T)
- overviewHasVerifyOrClose · function · L723-L740 — func overviewHasVerifyOrClose(overview map[string]any, host string) bool
- distinctHostIntentTag · function · L742-L744 — func distinctHostIntentTag(i int) string
- TestStagnationConsistencyWithAuthoritativePGState · function · L746-L862 — func TestStagnationConsistencyWithAuthoritativePGState(t *testing.T)
- TestDetectInfoGainStagnationIgnoresUntrustedProvenance · function · L864-L927 — func TestDetectInfoGainStagnationIgnoresUntrustedProvenance(t *testing.T)
- TestDetectInfoGainStagnationUpdatesHostForEarlierIntent · function · L929-L953 — func TestDetectInfoGainStagnationUpdatesHostForEarlierIntent(t *testing.T)
- TestClassifyFindingVulnClassRejectsNegatedAndUnconfirmedRCE · function · L955-L1010 — func TestClassifyFindingVulnClassRejectsNegatedAndUnconfirmedRCE(t *testing.T)
