# db/puct_test.go

- TestPuctSchedulerEnabled · function · L13-L20 — func TestPuctSchedulerEnabled(t *testing.T)
- TestPuctKeys · function · L22-L64 — func TestPuctKeys(t *testing.T)
- puctAt · function · L66-L66 — func puctAt(host, route string) PuctPath
- repeatOutcome · function · L69-L71 — func repeatOutcome(p PuctPath, reward float64, n int) []PuctOutcome
- TestPuctOrderNeedsAReason · function · L73-L107 — func TestPuctOrderNeedsAReason(t *testing.T)
- puctScores · function · L110-L127 — func puctScores(items []PuctItem, s PuctState, path ...string) []float64
- wantScores · function · L129-L140 — func wantScores(t *testing.T, what string, got []float64, want ...float64)
- TestPuctScores · function · L144-L198 — func TestPuctScores(t *testing.T)
- TestPuctSignals · function · L200-L232 — func TestPuctSignals(t *testing.T)
- TestPuctOrderTies · function · L234-L268 — func TestPuctOrderTies(t *testing.T)
- TestPuctOrderSpreads · function · L270-L307 — func TestPuctOrderSpreads(t *testing.T)
- randomPuct · function · L309-L327 — func randomPuct(r *rand.Rand, items, outcomes int) ([]PuctItem, PuctState)
- TestPuctProperties · function · L329-L377 — func TestPuctProperties(t *testing.T)
- BenchmarkPuctOrder · function · L379-L384 — func BenchmarkPuctOrder(b *testing.B)
- BenchmarkPuctOrderFrontier · function · L386-L394 — func BenchmarkPuctOrderFrontier(b *testing.B)
- TestRankFrontierCells · function · L397-L481 — func TestRankFrontierCells(t *testing.T)
