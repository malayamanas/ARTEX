# db/llm_usage_cost_test.go

- costProfiles · function · L12-L28 — func costProfiles(t *testing.T, d *DB) (priced, unpriced string)
- assertCost · function · L30-L38 — func assertCost(t *testing.T, got *float64, want float64)
- TestCostSeparatesFreshReadAndWriteBuckets · function · L42-L78 — func TestCostSeparatesFreshReadAndWriteBuckets(t *testing.T)
- TestUsageByProfileCostAggregatesRows · function · L81-L128 — func TestUsageByProfileCostAggregatesRows(t *testing.T)
- TestUsageByProfileCostAcrossArchives · function · L130-L196 — func TestUsageByProfileCostAcrossArchives(t *testing.T)
