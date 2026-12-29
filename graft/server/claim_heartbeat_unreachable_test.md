# server/claim_heartbeat_unreachable_test.go

- unreachableConnector · struct · L19-L19 — unreachableConnector
- Connect · method · L21-L24 — func (u unreachableConnector) Connect(context.Context) (driver.Conn, error)
- Driver · method · L26-L26 — func (u unreachableConnector) Driver() driver.Driver
- TestClaimHeartbeatCancelsWhenClaimCannotBeRenewed · function · L32-L64 — func TestClaimHeartbeatCancelsWhenClaimCannotBeRenewed(t *testing.T)
- stallingConn · struct · L69-L72 — stallingConn
- Prepare · method · L74-L76 — func (c stallingConn) Prepare(string) (driver.Stmt, error)
- Close · method · L77-L77 — func (c stallingConn) Close() error
- Begin · method · L78-L78 — func (c stallingConn) Begin() (driver.Tx, error)
- ExecContext · method · L80-L86 — func (c stallingConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error)
- stallingConnector · struct · L88-L88 — stallingConnector
- Connect · method · L90-L90 — func (s stallingConnector) Connect(context.Context) (driver.Conn, error)
- Driver · method · L91-L91 — func (s stallingConnector) Driver() driver.Driver
- TestClaimHeartbeatCancelsWhenRenewalStalls · function · L96-L132 — func TestClaimHeartbeatCancelsWhenRenewalStalls(t *testing.T)
- TestClaimHeartbeatCountsLeaseFromBeforeSlowClaim · function · L137-L171 — func TestClaimHeartbeatCountsLeaseFromBeforeSlowClaim(t *testing.T)
