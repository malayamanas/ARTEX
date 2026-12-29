# db/intent_wake_test.go

- woken · function · L11-L18 — func woken(wake <-chan struct{}) bool
- TestWakeWorkers · function · L20-L55 — func TestWakeWorkers(t *testing.T)
- addReadyIntent · function · L57-L64 — func addReadyIntent(t *testing.T, s *ExplorationStore, priority int, payload map[string]any) int64
- TestClaimNextReadyIntentConcurrently · function · L66-L115 — func TestClaimNextReadyIntentConcurrently(t *testing.T)
- setIntentUnix · function · L117-L122 — func setIntentUnix(t *testing.T, d *DB, id int64, sql string)
- TestClaimNextReadyIntentFollowsReadyFrontier · function · L125-L175 — func TestClaimNextReadyIntentFollowsReadyFrontier(t *testing.T)
- TestClaimNextReadyIntentAndRowLocks · function · L177-L231 — func TestClaimNextReadyIntentAndRowLocks(t *testing.T)
- TestNextIntentDue · function · L233-L289 — func TestNextIntentDue(t *testing.T)
