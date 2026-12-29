# db/task_context_lock_test.go

- TestTaskLLMProfileMutationsLockTaskBeforeProfile · function · L10-L106 — func TestTaskLLMProfileMutationsLockTaskBeforeProfile(t *testing.T)
- TestDeleteProfileLocksNonTaskReferencesBeforeProfile · function · L108-L221 — func TestDeleteProfileLocksNonTaskReferencesBeforeProfile(t *testing.T)
- TestNonTaskProfileMutationsLockReferenceBeforeProfile · function · L223-L323 — func TestNonTaskProfileMutationsLockReferenceBeforeProfile(t *testing.T)
- TestCreateConversationAndDeleteProfileDoNotDeadlock · function · L325-L404 — func TestCreateConversationAndDeleteProfileDoNotDeadlock(t *testing.T)
- createResult · struct · L357-L360 — createResult
- TestDeleteProfileRetriesReferenceCommittedAfterInitialScan · function · L406-L471 — func TestDeleteProfileRetriesReferenceCommittedAfterInitialScan(t *testing.T)
- openSingleConnectionTestDB · function · L473-L490 — func openSingleConnectionTestDB(t *testing.T, dsn string) (*DB, int)
- waitForBackendBlock · function · L492-L510 — func waitForBackendBlock(observer *DB, pid int, done <-chan error) error
- assertProfilesUnlocked · function · L512-L525 — func assertProfilesUnlocked(t *testing.T, d *DB, profileIDs ...int64)
- waitForMutationResult · function · L527-L534 — func waitForMutationResult(done <-chan error) error
