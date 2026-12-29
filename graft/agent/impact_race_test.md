# agent/impact_race_test.go

- raceAnswer · struct · L19-L23 — raceAnswer
- testBatch · function · L26-L39 — func testBatch(method string, perRound int, answers ...raceAnswer) *raceBatch
- raceCite · function · L42-L50 — func raceCite(b *raceBatch, attempts ...int) []citedExchange
- TestImpactRace · function · L52-L121 — func TestImpactRace(t *testing.T)
- TestNewRaceBatchTellsRequestsApart · function · L124-L142 — func TestNewRaceBatchTellsRequestsApart(t *testing.T)
- TestNewRaceBatchComparesABoundedAnswer · function · L146-L154 — func TestNewRaceBatchComparesABoundedAnswer(t *testing.T)
- TestRaceRegistryBounds · function · L156-L177 — func TestRaceRegistryBounds(t *testing.T)
- TestDropRaceBatches · function · L179-L188 — func TestDropRaceBatches(t *testing.T)
- TestRaceRegistryConcurrency · function · L190-L209 — func TestRaceRegistryConcurrency(t *testing.T)
- TestRaceHTTPToolRemembersItsBatch · function · L212-L245 — func TestRaceHTTPToolRemembersItsBatch(t *testing.T)
