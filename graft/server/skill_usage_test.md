# server/skill_usage_test.go

- skillUsageCaptureDriver · struct · L19-L21 — skillUsageCaptureDriver
- skillUsageCaptureConn · struct · L28-L30 — skillUsageCaptureConn
- Open · method · L32-L34 — func (d *skillUsageCaptureDriver) Open(string) (driver.Conn, error)
- Prepare · method · L36-L38 — func (c *skillUsageCaptureConn) Prepare(string) (driver.Stmt, error)
- Close · method · L40-L40 — func (c *skillUsageCaptureConn) Close() error
- Begin · method · L42-L44 — func (c *skillUsageCaptureConn) Begin() (driver.Tx, error)
- ExecContext · method · L46-L49 — func (c *skillUsageCaptureConn) ExecContext(_ context.Context, _ string, args []driver.NamedValue) (driver.Result, error)
- TestSkillUsageRecordTruncatesUnknownNameAtRuneBoundary · function · L51-L103 — func TestSkillUsageRecordTruncatesUnknownNameAtRuneBoundary(t *testing.T)
- TestSkillUsageRecordPreservesLongInstalledSkillNames · function · L105-L145 — func TestSkillUsageRecordPreservesLongInstalledSkillNames(t *testing.T)
