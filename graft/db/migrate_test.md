# db/migrate_test.go

- TestLoadMigrationsValidation · function · L18-L43 — func TestLoadMigrationsValidation(t *testing.T)
- scratchDSN · function · L47-L79 — func scratchDSN(t *testing.T, suffix string) string
- withEmbedded · function · L82-L94 — func withEmbedded(t *testing.T, extra fstest.MapFS) fstest.MapFS
- appliedMigration · struct · L96-L100 — appliedMigration
- readApplied · function · L102-L121 — func readApplied(t *testing.T, d *DB) []appliedMigration
- assertEmbeddedApplied · function · L125-L161 — func assertEmbeddedApplied(t *testing.T, d *DB) []appliedMigration
- TestEmbeddedMigrationsContiguous · function · L164-L181 — func TestEmbeddedMigrationsContiguous(t *testing.T)
- assertReopenIsNoop · function · L185-L207 — func assertReopenIsNoop(t *testing.T, dsn string, before []appliedMigration)
- TestOpenRecordsEmbeddedMigrations · function · L211-L220 — func TestOpenRecordsEmbeddedMigrations(t *testing.T)
- TestOpenMigratesFreshDatabase · function · L222-L236 — func TestOpenMigratesFreshDatabase(t *testing.T)
- TestOpenAdoptsExistingTablesWithoutSchemaMigrations · function · L241-L286 — func TestOpenAdoptsExistingTablesWithoutSchemaMigrations(t *testing.T)
- TestPathScopeReviewMigrationReplay · function · L288-L336 — func TestPathScopeReviewMigrationReplay(t *testing.T)
- TestMigrationsApplyNewVersionOnceInOrder · function · L345-L366 — func TestMigrationsApplyNewVersionOnceInOrder(t *testing.T)
- TestMigrationsFailClosed · function · L368-L401 — func TestMigrationsFailClosed(t *testing.T)
- TestFailingMigrationRollsBackAndBlocksOpen · function · L403-L439 — func TestFailingMigrationRollsBackAndBlocksOpen(t *testing.T)
- TestMigrationsRefuseOutOfOrderVersion · function · L443-L494 — func TestMigrationsRefuseOutOfOrderVersion(t *testing.T)
- TestLessonWithdrawnMigrationKeepsExistingEvidence · function · L498-L586 — func TestLessonWithdrawnMigrationKeepsExistingEvidence(t *testing.T)
- TestMigrate0040ConversationTurbo · function · L588-L683 — func TestMigrate0040ConversationTurbo(t *testing.T)
