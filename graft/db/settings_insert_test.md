# db/settings_insert_test.go

- TestInsertSettingIfAbsentDoesNotOverwrite · function · L18-L52 — func TestInsertSettingIfAbsentDoesNotOverwrite(t *testing.T)
- testPasswordUser · function · L56-L64 — func testPasswordUser(t *testing.T, d *DB, name string) *User
- userHash · function · L66-L73 — func userHash(t *testing.T, d *DB, id int64) string
- TestRotatePasswordRollsBackHashWhenVersionCannotIncrement · function · L76-L125 — func TestRotatePasswordRollsBackHashWhenVersionCannotIncrement(t *testing.T)
- TestPasswordWritesRevokeUserSessions · function · L130-L182 — func TestPasswordWritesRevokeUserSessions(t *testing.T)
- TestInsertPasswordKeepsVersionIncreasing · function · L187-L225 — func TestInsertPasswordKeepsVersionIncreasing(t *testing.T)
- TestInsertPasswordOnlyOnce · function · L228-L259 — func TestInsertPasswordOnlyOnce(t *testing.T)
- TestMovePasswordSetting · function · L267-L406 — func TestMovePasswordSetting(t *testing.T)
