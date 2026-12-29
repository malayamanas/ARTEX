# db/side_questions.go

- lockSideParent · function · L20-L35 — func lockSideParent(ctx context.Context, tx *sql.Tx, p sidequestion.Parent) error
- nullableSideID · function · L37-L42 — func nullableSideID(id int64) any
- SaveSideSnapshot · method · L44-L65 — func (d *DB) SaveSideSnapshot(ctx context.Context, s sidequestion.Snapshot) error
- SideSnapshot · method · L67-L79 — func (d *DB) SideSnapshot(ctx context.Context, key string) (*sidequestion.Snapshot, error)
- ExistingSideRequest · method · L83-L89 — func (d *DB) ExistingSideRequest(ctx context.Context, key, client string) (*sidequestion.Exchange, error)
- scanSide · function · L91-L106 — func scanSide(row interface{ Scan(...any) error }) (sidequestion.Exchange, error)
- SideRequest · method · L108-L114 — func (d *DB) SideRequest(ctx context.Context, id string) (*sidequestion.Exchange, error)
- CurrentSideRequest · method · L116-L122 — func (d *DB) CurrentSideRequest(ctx context.Context, key string) (*sidequestion.Exchange, error)
- SideHistory · method · L124-L126 — func (d *DB) SideHistory(ctx context.Context, key string, before int64, limit int) ([]sidequestion.Exchange, error)
- SideReplay · method · L128-L135 — func (d *DB) SideReplay(ctx context.Context, key string) ([]sidequestion.Exchange, error)
- scanSideRows · function · L137-L137 — func scanSideRows(rows *sql.Rows) (sidequestion.Exchange, error)
- StartSideRequest · method · L139-L178 — func (d *DB) StartSideRequest(ctx context.Context, s sidequestion.Snapshot, clientID, question string) (*sidequestion.Exchange, bool, error)
- UpdateSideRequest · method · L182-L198 — func (d *DB) UpdateSideRequest(ctx context.Context, e sidequestion.Exchange) (bool, error)
- ClearSideHistory · method · L200-L213 — func (d *DB) ClearSideHistory(ctx context.Context, key string) error
- SideMemory · method · L215-L225 — func (d *DB) SideMemory(ctx context.Context, e sidequestion.Exchange) (sidequestion.Memory, error)
- SideReplayPage · method · L229-L245 — func (d *DB) SideReplayPage(ctx context.Context, e sidequestion.Exchange, after int64) ([]sidequestion.Exchange, error)
- SaveSideMemory · method · L247-L262 — func (d *DB) SaveSideMemory(ctx context.Context, e sidequestion.Exchange, memory sidequestion.Memory) error
- InterruptSideRequests · method · L264-L267 — func (d *DB) InterruptSideRequests(ctx context.Context) error
