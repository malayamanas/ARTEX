# db/puct_store.go

- IntentRecord · struct · L30-L34 — IntentRecord
- IntentEvidence · struct · L47-L54 — IntentEvidence
- IntentReward · function · L59-L77 — func IntentReward(state string, ev IntentEvidence) (float64, string)
- RecordIntentOutcome · method · L87-L142 — func (s *ExplorationStore) RecordIntentOutcome(ctx context.Context, intentID int64, token, state string, path PuctPath) (IntentRecord, error)
- PuctOutcomes · method · L149-L181 — func (s *ExplorationStore) PuctOutcomes(ctx context.Context) (outcomes []PuctOutcome, total int, err error)
- RunningIntents · method · L184-L188 — func (s *ExplorationStore) RunningIntents(ctx context.Context) ([]*Node, error)
- ClaimRankedIntent · method · L192-L208 — func (s *ExplorationStore) ClaimRankedIntent(owner string, ids []int64) (*Node, string, error)
- withoutIntentRecord · function · L213-L229 — func withoutIntentRecord(payload []byte) json.RawMessage
- SetPuctSignals · method · L233-L239 — func (d *DB) SetPuctSignals(fn func(taskID int64) []PuctSignal)
- rankFrontier · method · L243-L267 — func (s *AssetStore) rankFrontier(taskID int64, cells []FrontierCell, topN int)
- rankFrontierCells · function · L272-L300 — func rankFrontierCells(cells []FrontierCell, state PuctState, topN int)
- group · struct · L276-L279 — group
