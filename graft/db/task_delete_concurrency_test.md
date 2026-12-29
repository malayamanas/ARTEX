# db/task_delete_concurrency_test.go

- TestDeleteTaskTrafficHostsUseOneLockedTransaction · function · L13-L132 — func TestDeleteTaskTrafficHostsUseOneLockedTransaction(t *testing.T)
- createTaskDeleteRaceFixture · function · L134-L154 — func createTaskDeleteRaceFixture(t *testing.T, d *DB) (first, second *Task, host string, rootAssetID int64)
- openTaskDeleteTestDB · function · L156-L173 — func openTaskDeleteTestDB(t *testing.T, dsn string) (*DB, int)
- waitForTaskDeleteBlock · function · L175-L193 — func waitForTaskDeleteBlock(observer *DB, pid int, done <-chan error) error
- waitForTaskDeleteResult · function · L195-L202 — func waitForTaskDeleteResult(done <-chan error) error
- containsDeleteHost · function · L204-L206 — func containsDeleteHost(hosts []string, want string) bool
