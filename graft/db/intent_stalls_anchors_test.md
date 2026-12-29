# db/intent_stalls_anchors_test.go

- endedAnchorsConnector · struct · L13-L13 — endedAnchorsConnector
- Connect · method · L15-L17 — func (c *endedAnchorsConnector) Connect(context.Context) (driver.Conn, error)
- Driver · method · L18-L18 — func (c *endedAnchorsConnector) Driver() driver.Driver
- endedAnchorsConn · struct · L20-L20 — endedAnchorsConn
- Prepare · method · L22-L22 — func (c *endedAnchorsConn) Prepare(string) (driver.Stmt, error)
- Close · method · L23-L23 — func (c *endedAnchorsConn) Close() error
- Begin · method · L24-L24 — func (c *endedAnchorsConn) Begin() (driver.Tx, error)
- QueryContext · method · L25-L33 — func (c *endedAnchorsConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error)
- endedAnchorsRows · struct · L35-L38 — endedAnchorsRows
- Columns · method · L40-L40 — func (r *endedAnchorsRows) Columns() []string
- Close · method · L41-L41 — func (r *endedAnchorsRows) Close() error
- Next · method · L42-L49 — func (r *endedAnchorsRows) Next(dest []driver.Value) error
- TestEndedIntentsLoadsAnchors · function · L51-L72 — func TestEndedIntentsLoadsAnchors(t *testing.T)
