# db/finding_retests.go

- truncateRunes · function · L19-L26 — func truncateRunes(s string, n int) string
- FindingRetest · struct · L40-L54 — FindingRetest
- ActiveFindingRetest · struct · L60-L65 — ActiveFindingRetest
- ListActiveFindingRetests · method · L67-L83 — func (d *DB) ListActiveFindingRetests(ctx context.Context) ([]ActiveFindingRetest, error)
- scanRetest · function · L85-L93 — func scanRetest(row interface{ Scan(...any) error }) (*FindingRetest, error)
- CreateFindingRetest · method · L98-L100 — func (d *DB) CreateFindingRetest(ctx context.Context, findingID int64, notes string) (*FindingRetest, *Conversation, bool, error)
- createFindingRetest · method · L104-L118 — func (d *DB) createFindingRetest(ctx context.Context, findingID int64, notes string, room *CleanRoomRecord) (*FindingRetest, *Conversation, bool, error)
- createFindingRetestTx · function · L123-L173 — func createFindingRetestTx(ctx context.Context, tx *sql.Tx, findingID int64, notes string, room *CleanRoomRecord) (*FindingRetest, *Conversation, bool, error)
- InitialMessage · method · L175-L181 — func (r *FindingRetest) InitialMessage() string
- ListFindingRetests · method · L183-L198 — func (d *DB) ListFindingRetests(findingID int64) ([]*FindingRetest, error)
- FindingRetestForConversation · method · L200-L207 — func (d *DB) FindingRetestForConversation(ctx context.Context, conversationID int64) (*FindingRetest, error)
- FailPendingRetestForConversation · method · L215-L219 — func (d *DB) FailPendingRetestForConversation(conversationID int64, reason string) error
- StartFindingRetest · method · L221-L228 — func (d *DB) StartFindingRetest(ctx context.Context, id int64) (bool, error)
- RecordFindingRetestResult · method · L234-L266 — func (d *DB) RecordFindingRetestResult(ctx context.Context, conversationID int64, verdict, summary, evidence, negativeControl string) error
- FinishFindingRetest · method · L271-L344 — func (d *DB) FinishFindingRetest(id int64, status, reason string) error
- RecoverFindingRetests · method · L346-L352 — func (d *DB) RecoverFindingRetests() error
