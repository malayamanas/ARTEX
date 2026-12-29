# db/retarget_rows_error_test.go

- retargetRowsErrDriver · struct · L23-L23 — retargetRowsErrDriver
- retargetRowsErrConn · struct · L24-L24 — retargetRowsErrConn
- retargetRowsErrTx · struct · L25-L25 — retargetRowsErrTx
- retargetRowsErrRows · struct · L26-L31 — retargetRowsErrRows
- Open · method · L33-L35 — func (d retargetRowsErrDriver) Open(string) (driver.Conn, error)
- Prepare · method · L36-L38 — func (retargetRowsErrConn) Prepare(string) (driver.Stmt, error)
- Close · method · L39-L39 — func (retargetRowsErrConn) Close() error
- Begin · method · L40-L42 — func (retargetRowsErrConn) Begin() (driver.Tx, error)
- BeginTx · method · L43-L45 — func (retargetRowsErrConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error)
- Commit · method · L46-L46 — func (retargetRowsErrTx) Commit() error
- Rollback · method · L47-L47 — func (retargetRowsErrTx) Rollback() error
- ExecContext · method · L49-L51 — func (retargetRowsErrConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error)
- QueryContext · method · L53-L77 — func (c retargetRowsErrConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error)
- Columns · method · L79-L79 — func (r *retargetRowsErrRows) Columns() []string
- Close · method · L80-L80 — func (r *retargetRowsErrRows) Close() error
- Next · method · L81-L92 — func (r *retargetRowsErrRows) Next(dest []driver.Value) error
- TestRetargetTaskReturnsRowsErr · function · L96-L119 — func TestRetargetTaskReturnsRowsErr(t *testing.T)
