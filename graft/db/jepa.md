# db/jepa.go

- JepaSurprise · struct · L20-L31 — JepaSurprise
- AddJepaCounts · method · L35-L62 — func (d *DB) AddJepaCounts(ctx context.Context, taskID int64, delta jepa.Delta) error
- JepaCounts · method · L65-L77 — func (d *DB) JepaCounts(ctx context.Context, taskID int64) (jepa.Counters, jepa.Calibration, error)
- RecordJepaSurprise · method · L85-L95 — func (d *DB) RecordJepaSurprise(ctx context.Context, s jepa.Signal) (id int64, ok bool, err error)
- SetJepaSurpriseNode · method · L98-L101 — func (d *DB) SetJepaSurpriseNode(ctx context.Context, id, nodeID int64) error
- JepaSurprises · method · L104-L127 — func (d *DB) JepaSurprises(ctx context.Context, taskID int64, limit int) ([]JepaSurprise, error)
- TaskAssetForHost · method · L134-L151 — func (s *AssetStore) TaskAssetForHost(ctx context.Context, taskID int64, host string, port int) (int64, error)
