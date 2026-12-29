# db/users_test.go

- openScratch · function · L13-L22 — func openScratch(t *testing.T, suffix string) (string, *DB)
- rerunUsersMigration · function · L26-L38 — func rerunUsersMigration(t *testing.T, d *DB, dsn string) *DB
- mustBreakGlass · function · L40-L53 — func mustBreakGlass(t *testing.T, d *DB) *User
- countUsers · function · L55-L62 — func countUsers(t *testing.T, d *DB) int
- TestUsersMigrationFreshInstall · function · L66-L76 — func TestUsersMigrationFreshInstall(t *testing.T)
- TestUsersMigrationUpgradeKeepsPasswordInSetting · function · L81-L111 — func TestUsersMigrationUpgradeKeepsPasswordInSetting(t *testing.T)
- TestUsersMigrationNamesChecks · function · L115-L141 — func TestUsersMigrationNamesChecks(t *testing.T)
- TestUsersStore · function · L143-L435 — func TestUsersStore(t *testing.T)
