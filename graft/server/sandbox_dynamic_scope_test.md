# server/sandbox_dynamic_scope_test.go

- fakeScopeRow · struct · L23-L32 — fakeScopeRow
- fakeScopeDB · struct · L34-L37 — fakeScopeDB
- setApproved · method · L39-L47 — func (f *fakeScopeDB) setApproved(taskID int64, domain string, approved bool)
- Connect · method · L49-L51 — func (f *fakeScopeDB) Connect(context.Context) (driver.Conn, error)
- Driver · method · L53-L53 — func (f *fakeScopeDB) Driver() driver.Driver
- fakeScopeDriver · struct · L55-L55 — fakeScopeDriver
- Open · method · L57-L59 — func (fakeScopeDriver) Open(string) (driver.Conn, error)
- fakeScopeConn · struct · L61-L63 — fakeScopeConn
- Prepare · method · L65-L67 — func (c *fakeScopeConn) Prepare(string) (driver.Stmt, error)
- Close · method · L68-L68 — func (c *fakeScopeConn) Close() error
- Begin · method · L69-L69 — func (c *fakeScopeConn) Begin() (driver.Tx, error)
- QueryContext · method · L71-L109 — func (c *fakeScopeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error)
- fakeScopeRows · struct · L111-L115 — fakeScopeRows
- Columns · method · L117-L117 — func (r *fakeScopeRows) Columns() []string
- Close · method · L118-L118 — func (r *fakeScopeRows) Close() error
- Next · method · L119-L126 — func (r *fakeScopeRows) Next(dest []driver.Value) error
- openFakeScopePG · function · L128-L134 — func openFakeScopePG(t *testing.T, initial []fakeScopeRow) (*db.DB, *fakeScopeDB)
- TestEngineTaskSandboxRefreshesApprovedRootDomainMidRun · function · L142-L294 — func TestEngineTaskSandboxRefreshesApprovedRootDomainMidRun(t *testing.T)
