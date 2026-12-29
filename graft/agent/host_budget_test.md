# agent/host_budget_test.go

- run · method · L16-L19 — func (b *HostBudget) run(id int64, host string, s Spend, w WriteCounts)
- tokens · function · L21-L21 — func tokens(n int64) Spend
- pressures · function · L23-L29 — func pressures(b *HostBudget, keep func(string) bool) map[string]float64
- TestHostPressure · function · L31-L78 — func TestHostPressure(t *testing.T)
- run · struct · L33-L37 — run
- TestHostPressureForgets · function · L81-L100 — func TestHostPressureForgets(t *testing.T)
- TestHostBudgetCharges · function · L102-L142 — func TestHostBudgetCharges(t *testing.T)
- TestHostPressureUsesTheCost · function · L145-L158 — func TestHostPressureUsesTheCost(t *testing.T)
- TestHostPressureKeepsOnlyTheHostsInPlay · function · L160-L173 — func TestHostPressureKeepsOnlyTheHostsInPlay(t *testing.T)
- TestHostBudgetIsBounded · function · L175-L190 — func TestHostBudgetIsBounded(t *testing.T)
- TestHostBudgetIgnoresLateRequestsAndSupportsRerun · function · L192-L232 — func TestHostBudgetIgnoresLateRequestsAndSupportsRerun(t *testing.T)
- TestHostBudgetReconcilesLateCost · function · L234-L274 — func TestHostBudgetReconcilesLateCost(t *testing.T)
- TestHostBudgetConcurrentUse · function · L276-L302 — func TestHostBudgetConcurrentUse(t *testing.T)
- TestSpendMeterCountsCalls · function · L304-L322 — func TestSpendMeterCountsCalls(t *testing.T)
- TestPlannerSeesHostSignals · function · L324-L393 — func TestPlannerSeesHostSignals(t *testing.T)
