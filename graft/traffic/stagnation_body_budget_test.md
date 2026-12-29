# traffic/stagnation_body_budget_test.go

- stagnationBudgetSample · function · L9-L19 — func stagnationBudgetSample(i int, body []byte) StagnationSample
- stagnationBudgetKey · function · L21-L23 — func stagnationBudgetKey(i int) EndpointKey
- retainedBodies · function · L27-L38 — func retainedBodies(t *testing.T, tr *StagnationTracker) (bytes int, entries int)
- TestStagnationTrackerBoundsRetainedBodyBytes · function · L44-L57 — func TestStagnationTrackerBoundsRetainedBodyBytes(t *testing.T)
- TestStagnationTrackerEvictsLeastRecentlyObserved · function · L62-L131 — func TestStagnationTrackerEvictsLeastRecentlyObserved(t *testing.T)
- TestStagnationTrackerChargesAllocatedCapacity · function · L135-L158 — func TestStagnationTrackerChargesAllocatedCapacity(t *testing.T)
- TestStagnationTrackerKeepsSmallBodyScansWhole · function · L162-L175 — func TestStagnationTrackerKeepsSmallBodyScansWhole(t *testing.T)
