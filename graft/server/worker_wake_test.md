# server/worker_wake_test.go

- idleWorkers · method · L17-L42 — func (f *banFixture) idleWorkers(n int, poll time.Duration) (stop func())
- looks · method · L44-L48 — func (f *banFixture) looks() (attempts, waits int)
- waitForWaits · method · L50-L53 — func (f *banFixture) waitForWaits(n int)
- TestSignalWakesEveryIdleWorkerOnce · function · L56-L69 — func TestSignalWakesEveryIdleWorkerOnce(t *testing.T)
- TestSignalBetweenClaimAndWaitIsNotLost · function · L73-L86 — func TestSignalBetweenClaimAndWaitIsNotLost(t *testing.T)
- TestIdleWorkerPolls · function · L89-L94 — func TestIdleWorkerPolls(t *testing.T)
- TestClaimInOneStatementOnlyWithoutHostState · function · L97-L122 — func TestClaimInOneStatementOnlyWithoutHostState(t *testing.T)
- TestClaimNextWaitsForALockedIntent · function · L126-L160 — func TestClaimNextWaitsForALockedIntent(t *testing.T)
- TestIdleWorkerStartsNewWork · function · L164-L213 — func TestIdleWorkerStartsNewWork(t *testing.T)
