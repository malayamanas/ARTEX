# db/fact_capture_migration_test.go

- insertFactCaptureFixture · function · L31-L39 — func insertFactCaptureFixture(t *testing.T, d *DB, expID int64, kind, state, payload string) int64
- assertFactCaptureFixture · function · L41-L53 — func assertFactCaptureFixture(t *testing.T, d *DB, id int64, want string, wantVersion int)
- TestLegacyFactCaptureMigration · function · L55-L119 — func TestLegacyFactCaptureMigration(t *testing.T)
