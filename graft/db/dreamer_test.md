# db/dreamer_test.go

- dreamerUpgradeTask · function · L14-L26 — func dreamerUpgradeTask(t *testing.T, dsn string, through int) (*DB, *Task)
- TestDreamerMigrationUpgradeReplayAndReopen · function · L28-L77 — func TestDreamerMigrationUpgradeReplayAndReopen(t *testing.T)
- replayDreamerDDL · function · L79-L91 — func replayDreamerDDL(t *testing.T, d *DB, file string) []byte
- TestDreamerBatchIsolationPagingAndIdempotence · function · L93-L148 — func TestDreamerBatchIsolationPagingAndIdempotence(t *testing.T)
- dreamerMigrationsThrough · function · L151-L164 — func dreamerMigrationsThrough(t *testing.T, version int) fs.FS
