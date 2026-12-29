# db/rows_err_test.go

- midStreamErrDriver · struct · L14-L14 — midStreamErrDriver
- midStreamErrConn · struct · L15-L15 — midStreamErrConn
- midStreamErrRows · struct · L16-L16 — midStreamErrRows
- Open · method · L18-L18 — func (midStreamErrDriver) Open(string) (driver.Conn, error)
- Prepare · method · L19-L19 — func (midStreamErrConn) Prepare(string) (driver.Stmt, error)
- Close · method · L20-L20 — func (midStreamErrConn) Close() error
- Begin · method · L21-L21 — func (midStreamErrConn) Begin() (driver.Tx, error)
- QueryContext · method · L22-L24 — func (midStreamErrConn) QueryContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Rows, error)
- Columns · method · L26-L28 — func (r *midStreamErrRows) Columns() []string
- Close · method · L29-L29 — func (r *midStreamErrRows) Close() error
- Next · method · L30-L45 — func (r *midStreamErrRows) Next(dest []driver.Value) error
- TestLogsMethodsReturnRowsErr · function · L49-L66 — func TestLogsMethodsReturnRowsErr(t *testing.T)
