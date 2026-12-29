# server/stall_escalation_anchors_test.go

- hostStallsConnector · struct · L14-L14 — hostStallsConnector
- Connect · method · L16-L18 — func (c *hostStallsConnector) Connect(context.Context) (driver.Conn, error)
- Driver · method · L19-L19 — func (c *hostStallsConnector) Driver() driver.Driver
- hostStallsConn · struct · L21-L21 — hostStallsConn
- Prepare · method · L23-L23 — func (c *hostStallsConn) Prepare(string) (driver.Stmt, error)
- Close · method · L24-L24 — func (c *hostStallsConn) Close() error
- Begin · method · L25-L25 — func (c *hostStallsConn) Begin() (driver.Tx, error)
- QueryContext · method · L26-L66 — func (c *hostStallsConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error)
- hostStallsRows · struct · L68-L72 — hostStallsRows
- Columns · method · L74-L74 — func (r *hostStallsRows) Columns() []string
- Close · method · L75-L75 — func (r *hostStallsRows) Close() error
- Next · method · L76-L83 — func (r *hostStallsRows) Next(dest []driver.Value) error
- TestHostStallsIsolatesAnchorOnlyIntents · function · L85-L137 — func TestHostStallsIsolatesAnchorOnlyIntents(t *testing.T)
