# db/finding_assets_test.go

- cleanupTreeFixtures · function · L16-L19 — func cleanupTreeFixtures(d *DB, taskID int64, rootDomains ...string)
- seedTreeAsset · function · L22-L39 — func seedTreeAsset(t *testing.T, d *DB, kind string, cols map[string]any) int64
- nodeByKey · function · L41-L48 — func nodeByKey(tree *FindingAssetTree, key string) *FindingAssetNode
- TestBuildFindingAssetTree · function · L55-L161 — func TestBuildFindingAssetTree(t *testing.T)
- TestFindingAssetScopeFilter · function · L166-L246 — func TestFindingAssetScopeFilter(t *testing.T)
- TestFindingCompanyScopeFilter · function · L253-L398 — func TestFindingCompanyScopeFilter(t *testing.T)
