# db/clean_room.go

- CleanRoomRecord · struct · L33-L38 — CleanRoomRecord
- CleanRoomRun · struct · L41-L45 — CleanRoomRun
- withCleanRoomRecord · function · L47-L58 — func withCleanRoomRecord(snapshot []byte, record CleanRoomRecord) ([]byte, error)
- CleanRoom · method · L62-L70 — func (r *FindingRetest) CleanRoom() *CleanRoomRecord
- Active · method · L73-L73 — func (r *FindingRetest) Active() bool
- CreateCleanRoomRetest · method · L76-L78 — func (d *DB) CreateCleanRoomRetest(ctx context.Context, findingID int64, record CleanRoomRecord) (*FindingRetest, *Conversation, bool, error)
- CleanRoomRuns · method · L81-L101 — func (d *DB) CleanRoomRuns(ctx context.Context, findingID int64) ([]CleanRoomRun, error)
- SupersedeCleanRoom · method · L107-L111 — func (d *DB) SupersedeCleanRoom(ctx context.Context, findingID int64) error
- ApplyReportVerificationResult · struct · L123-L130 — ApplyReportVerificationResult
- ApplyReportVerification · method · L144-L239 — func (d *DB) ApplyReportVerification(ctx context.Context, findingID int64, expectedVersion *int64, status string, poe int, note string, decideCleanRoom func(finding *DBFinding, runs []CleanRoomRun) (status, note string, reserve *CleanRoomRecord)) (*ApplyReportVerificationResult, error)
- SetFindingVerificationNoteIfUnverified · method · L244-L255 — func (d *DB) SetFindingVerificationNoteIfUnverified(findingID int64, poe int, note string) (bool, error)
- SettleCleanRoom · method · L262-L322 — func (d *DB) SettleCleanRoom(ctx context.Context, retestID int64, passed bool, detail string) (bool, error)
- noteInterruptedCleanRooms · method · L326-L328 — func (d *DB) noteInterruptedCleanRooms() error
- settleStoppedCleanRooms · function · L332-L342 — func settleStoppedCleanRooms(tx interface { Exec(query string, args ...any) (sql.Result, error) }, reason string, ids []int64) error
