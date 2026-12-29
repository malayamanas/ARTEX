# db/task_archives_retry_test.go

- archiveRetryCaptureConnector · struct · L13-L15 — archiveRetryCaptureConnector
- Connect · method · L17-L19 — func (c *archiveRetryCaptureConnector) Connect(context.Context) (driver.Conn, error)
- Driver · method · L20-L20 — func (c *archiveRetryCaptureConnector) Driver() driver.Driver
- archiveRetryCaptureConn · struct · L22-L24 — archiveRetryCaptureConn
- Prepare · method · L26-L26 — func (c *archiveRetryCaptureConn) Prepare(string) (driver.Stmt, error)
- Close · method · L27-L27 — func (c *archiveRetryCaptureConn) Close() error
- Begin · method · L28-L28 — func (c *archiveRetryCaptureConn) Begin() (driver.Tx, error)
- CheckNamedValue · method · L29-L31 — func (c *archiveRetryCaptureConn) CheckNamedValue(*driver.NamedValue) error
- ExecContext · method · L32-L35 — func (c *archiveRetryCaptureConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error)
- QueryContext · method · L36-L62 — func (c *archiveRetryCaptureConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error)
- archiveRetryNoopTx · struct · L64-L64 — archiveRetryNoopTx
- Commit · method · L66-L66 — func (archiveRetryNoopTx) Commit() error
- Rollback · method · L67-L67 — func (archiveRetryNoopTx) Rollback() error
- archiveRetryRows · struct · L69-L73 — archiveRetryRows
- Columns · method · L75-L75 — func (r *archiveRetryRows) Columns() []string
- Close · method · L76-L76 — func (r *archiveRetryRows) Close() error
- Next · method · L77-L84 — func (r *archiveRetryRows) Next(dest []driver.Value) error
- TestQueueTaskArchiveRetryRefreshesSnapshotColumns · function · L86-L123 — func TestQueueTaskArchiveRetryRefreshesSnapshotColumns(t *testing.T)
