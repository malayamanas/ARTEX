# db/tools_secrets_test.go

- rawToolExec · function · L17-L24 — func rawToolExec(t *testing.T, d *DB, key string) string
- assertToolExecSealed · function · L28-L64 — func assertToolExecSealed(t *testing.T, d *DB, key, want string)
- jsonEqual · function · L66-L75 — func jsonEqual(t *testing.T, a, b string) bool
- TestToolExecSealedAtRest · function · L77-L127 — func TestToolExecSealedAtRest(t *testing.T)
- TestToolExecBackfillAndKeyChecks · function · L129-L184 — func TestToolExecBackfillAndKeyChecks(t *testing.T)
