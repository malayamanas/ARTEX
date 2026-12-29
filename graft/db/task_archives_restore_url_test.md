# db/task_archives_restore_url_test.go

- bigintArray · function · L13-L19 — func bigintArray(ids ...int64) string
- archivedAssetRows · function · L23-L37 — func archivedAssetRows(t *testing.T, d *DB, ids ...int64) []map[string]any
- restoreArchivedAssets · function · L40-L59 — func restoreArchivedAssets(t *testing.T, d *DB, taskID int64, rows []map[string]any) map[int64]int64
- restoreURLCleanup · function · L61-L63 — func restoreURLCleanup(d *DB)
- countRestoreURLRows · function · L65-L72 — func countRestoreURLRows(t *testing.T, d *DB, assetType, cleanURL string) int
- assertNoRestoreURLCredential · function · L74-L85 — func assertNoRestoreURLCredential(t *testing.T, d *DB, id int64)
- TestRestoreArchiveAssetsStripsURLUserinfo · function · L87-L150 — func TestRestoreArchiveAssetsStripsURLUserinfo(t *testing.T)
- TestRestoreArchiveAssetsReusesCleanURLRow · function · L152-L204 — func TestRestoreArchiveAssetsReusesCleanURLRow(t *testing.T)
- TestRestoreArchiveAssetsDedupsURLAcrossCredentials · function · L206-L234 — func TestRestoreArchiveAssetsDedupsURLAcrossCredentials(t *testing.T)
- TestRestoreArchiveAssetsLeavesDomainAndIPURLUntouched · function · L236-L284 — func TestRestoreArchiveAssetsLeavesDomainAndIPURLUntouched(t *testing.T)
