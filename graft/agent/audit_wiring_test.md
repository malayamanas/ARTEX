# agent/audit_wiring_test.go

- memoryNodes · struct · L24-L27 — memoryNodes
- add · method · L29-L36 — func (m *memoryNodes) add(kind, state string, payload map[string]any) int64
- Connect · method · L38-L38 — func (m *memoryNodes) Connect(context.Context) (driver.Conn, error)
- Driver · method · L39-L39 — func (m *memoryNodes) Driver() driver.Driver
- memoryConn · struct · L41-L41 — memoryConn
- Prepare · method · L43-L43 — func (memoryConn) Prepare(string) (driver.Stmt, error)
- Close · method · L44-L44 — func (memoryConn) Close() error
- Begin · method · L45-L45 — func (c memoryConn) Begin() (driver.Tx, error)
- Commit · method · L46-L46 — func (memoryConn) Commit() error
- Rollback · method · L47-L47 — func (memoryConn) Rollback() error
- ExecContext · method · L49-L51 — func (memoryConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error)
- QueryContext · method · L53-L82 — func (c memoryConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error)
- memoryStore · function · L84-L90 — func memoryStore(t *testing.T) (*memoryNodes, *db.ExplorationStore)
- TestAuditLeadsReachTheOverview · function · L94-L113 — func TestAuditLeadsReachTheOverview(t *testing.T)
- TestIngestedSourceIsMeasured · function · L115-L135 — func TestIngestedSourceIsMeasured(t *testing.T)
- TestProjectInvariantWiring · function · L139-L164 — func TestProjectInvariantWiring(t *testing.T)
