# agent/insert_assets_test.go

- testDB · function · L14-L25 — func testDB(t *testing.T) *db.DB
- callInsertAssets · function · L28-L42 — func callInsertAssets(t *testing.T, ts *ToolSet, payload any) map[string]any
- TestInsertAssetsSubdomainSideEffects · function · L48-L111 — func TestInsertAssetsSubdomainSideEffects(t *testing.T)
- TestInsertAssetsMultiIPSubdomain · function · L117-L159 — func TestInsertAssetsMultiIPSubdomain(t *testing.T)
- TestInsertAssetsHTTPServiceTechnologies · function · L165-L242 — func TestInsertAssetsHTTPServiceTechnologies(t *testing.T)
- TestInsertAssetsOtherService · function · L248-L303 — func TestInsertAssetsOtherService(t *testing.T)
- TestInsertAssetsMixedBatch · function · L309-L361 — func TestInsertAssetsMixedBatch(t *testing.T)
- TestInsertAssetsDedup · function · L367-L398 — func TestInsertAssetsDedup(t *testing.T)
- TestInsertAssetsRejectsHostnameIPPerItem · function · L406-L452 — func TestInsertAssetsRejectsHostnameIPPerItem(t *testing.T)
- TestInsertAssetsRuleLoadFailure · function · L454-L469 — func TestInsertAssetsRuleLoadFailure(t *testing.T)
- TestInsertAssetsRefusesWhenInterceptRulesUnavailable · function · L471-L498 — func TestInsertAssetsRefusesWhenInterceptRulesUnavailable(t *testing.T)
- TestAssetInterceptCandidatesIPv6URLHost · function · L503-L516 — func TestAssetInterceptCandidatesIPv6URLHost(t *testing.T)
- TestInsertAssetsFuzzyIPRuleBlocksIPv6Spellings · function · L521-L556 — func TestInsertAssetsFuzzyIPRuleBlocksIPv6Spellings(t *testing.T)
