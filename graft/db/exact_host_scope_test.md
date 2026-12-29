# db/exact_host_scope_test.go

- exactHostConnector · struct · L15-L15 — exactHostConnector
- Connect · method · L17-L19 — func (c *exactHostConnector) Connect(context.Context) (driver.Conn, error)
- Driver · method · L20-L20 — func (c *exactHostConnector) Driver() driver.Driver
- exactHostConn · struct · L22-L22 — exactHostConn
- Prepare · method · L24-L24 — func (c *exactHostConn) Prepare(string) (driver.Stmt, error)
- Close · method · L25-L25 — func (c *exactHostConn) Close() error
- Begin · method · L26-L26 — func (c *exactHostConn) Begin() (driver.Tx, error)
- QueryContext · method · L27-L45 — func (c *exactHostConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error)
- exactHostRows · struct · L47-L51 — exactHostRows
- Columns · method · L53-L53 — func (r *exactHostRows) Columns() []string
- Close · method · L54-L54 — func (r *exactHostRows) Close() error
- Next · method · L55-L62 — func (r *exactHostRows) Next(dest []driver.Value) error
- TestExactHostScopeSupport · function · L64-L130 — func TestExactHostScopeSupport(t *testing.T)
- TestExactHostCoverageIsolation · function · L132-L224 — func TestExactHostCoverageIsolation(t *testing.T)
