# db/intent_claim_test.go

- openClaimInstances · function · L14-L33 — func openClaimInstances(t *testing.T) (*DB, *ExplorationStore, *ExplorationStore)
- addClaimIntent · function · L35-L42 — func addClaimIntent(t *testing.T, store *ExplorationStore) int64
- claimIntentToken · function · L44-L51 — func claimIntentToken(t *testing.T, store *ExplorationStore, id int64, owner string) string
- ageClaimHeartbeat · function · L55-L60 — func ageClaimHeartbeat(t *testing.T, d *DB, id int64, age time.Duration)
- claimRow · struct · L62-L67 — claimRow
- readClaimRow · function · L69-L77 — func readClaimRow(t *testing.T, d *DB, id int64) claimRow
- mustResetRunning · function · L79-L88 — func mustResetRunning(t *testing.T, store *ExplorationStore, want int64)
- TestIntentClaimLiveClaimIsNotReclaimed · function · L90-L119 — func TestIntentClaimLiveClaimIsNotReclaimed(t *testing.T)
- TestIntentClaimExpiredClaimIsReclaimed · function · L121-L138 — func TestIntentClaimExpiredClaimIsReclaimed(t *testing.T)
- TestIntentClaimRestartReleasesExpiredFrontier · function · L142-L197 — func TestIntentClaimRestartReleasesExpiredFrontier(t *testing.T)
- TestIntentClaimLegacyRunningRowIsReclaimed · function · L201-L217 — func TestIntentClaimLegacyRunningRowIsReclaimed(t *testing.T)
- TestIntentClaimHeartbeatExtendsLease · function · L219-L242 — func TestIntentClaimHeartbeatExtendsLease(t *testing.T)
- TestIntentClaimStaleWorkerIsFencedAfterReclaim · function · L244-L291 — func TestIntentClaimStaleWorkerIsFencedAfterReclaim(t *testing.T)
- TestSettleIntentClaimBlockedAndStateConflict · function · L293-L319 — func TestSettleIntentClaimBlockedAndStateConflict(t *testing.T)
- TestClaimPausedIntentTokenStartsLease · function · L321-L344 — func TestClaimPausedIntentTokenStartsLease(t *testing.T)
- TestIntentClaimTakeoverRacesHeartbeatAtomically · function · L349-L395 — func TestIntentClaimTakeoverRacesHeartbeatAtomically(t *testing.T)
- TestIntentClaimColumnsMigrateIdempotently · function · L400-L457 — func TestIntentClaimColumnsMigrateIdempotently(t *testing.T)
