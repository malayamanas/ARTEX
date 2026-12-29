# db/dreamer.go

- DreamerBatch · struct · L13-L19 — DreamerBatch
- validateDreamerBatch · function · L21-L34 — func validateDreamerBatch(taskID int64, hash string, payload json.RawMessage) error
- SaveDreamerBatch · method · L39-L50 — func (d *DB) SaveDreamerBatch(ctx context.Context, taskID int64, hash string, payload json.RawMessage) (bool, error)
- DreamerBatches · method · L54-L56 — func (d *DB) DreamerBatches(ctx context.Context, taskID, before int64, limit int) ([]DreamerBatch, bool, error)
- DreamerCandidates · method · L60-L62 — func (d *DB) DreamerCandidates(ctx context.Context, taskID, before int64, limit int) ([]DreamerBatch, bool, error)
- dreamerBatches · method · L64-L98 — func (d *DB) dreamerBatches(ctx context.Context, taskID, before int64, limit int, candidatesOnly bool) ([]DreamerBatch, bool, error)
