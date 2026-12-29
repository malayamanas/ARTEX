# server/manager_delete_recover_linux_test.go

- leaveTaskFileStage · function · L15-L28 — func leaveTaskFileStage(t *testing.T, dataDir string) []string
- taskAliveFunc · function · L30-L32 — func taskAliveFunc(alive map[int64]bool) func(int64) (bool, error)
- TestRecoverTaskFileStagesRemovesStagingOfDeletedTask · function · L34-L46 — func TestRecoverTaskFileStagesRemovesStagingOfDeletedTask(t *testing.T)
- TestRecoverTaskFileStagesRestoresLiveTask · function · L48-L62 — func TestRecoverTaskFileStagesRestoresLiveTask(t *testing.T)
- TestRecoverTaskFileStagesKeepsConflictUnsharedAsRoot · function · L67-L110 — func TestRecoverTaskFileStagesKeepsConflictUnsharedAsRoot(t *testing.T)
- TestRecoverTaskFileStagesIgnoresOtherNames · function · L114-L154 — func TestRecoverTaskFileStagesIgnoresOtherNames(t *testing.T)
- TestRecoverTaskFileStagesKeepsUnexpectedEntriesAndLookupErrors · function · L158-L181 — func TestRecoverTaskFileStagesKeepsUnexpectedEntriesAndLookupErrors(t *testing.T)
