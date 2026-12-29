# db/db_test.go

- schemaExecFunc · type · L15-L15 — schemaExecFunc func(context.Context, string, ...any) (sql.Result, error)
- ExecContext · method · L17-L19 — func (f schemaExecFunc) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
- TestApplySchemaRetriesOnlyDeadlocks · function · L21-L54 — func TestApplySchemaRetriesOnlyDeadlocks(t *testing.T)
- TestCreateDatabaseSQLQuotesName · function · L56-L72 — func TestCreateDatabaseSQLQuotesName(t *testing.T)
- testDSN · function · L76-L83 — func testDSN(t *testing.T) string
- TestOpenSeed · function · L87-L134 — func TestOpenSeed(t *testing.T)
- TestRmBuiltinRulesLongOperandBeforeFlags · function · L136-L218 — func TestRmBuiltinRulesLongOperandBeforeFlags(t *testing.T)
- TestRecursiveDeleteEquivalentsRule · function · L220-L254 — func TestRecursiveDeleteEquivalentsRule(t *testing.T)
