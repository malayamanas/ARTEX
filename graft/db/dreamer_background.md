# db/dreamer_background.go

- DreamerEligibleActivitySQL · function · L22-L31 — func DreamerEligibleActivitySQL(alias string) string
- normalizeDreamerIntentSummary · function · L33-L35 — func normalizeDreamerIntentSummary(summary string) string
- DreamerState · struct · L37-L46 — DreamerState
- DreamerClaim · struct · L48-L62 — DreamerClaim
- DreamerModel · method · L68-L83 — func (d *DB) DreamerModel(ctx context.Context, taskID int64) (*LLMProfile, int64, error)
- scanDreamerSettings · function · L91-L95 — func scanDreamerSettings(row *sql.Row) (DreamerState, error)
- DreamerSettings · method · L97-L99 — func (d *DB) DreamerSettings(ctx context.Context, taskID int64) (DreamerState, error)
- SetDreamerEnabled · method · L101-L104 — func (d *DB) SetDreamerEnabled(ctx context.Context, taskID int64, enabled bool) error
- SaveDreamerSettings · method · L110-L134 — func (d *DB) SaveDreamerSettings(ctx context.Context, taskID int64, enabled bool, expected *int64) (DreamerState, error)
- DreamerDueTaskIDs · method · L140-L164 — func (d *DB) DreamerDueTaskIDs(ctx context.Context) ([]int64, error)
- lockDreamerTask · method · L170-L187 — func (d *DB) lockDreamerTask(ctx context.Context, taskID int64) (*sql.Tx, int64, error)
- ClaimDreamerPass · method · L191-L224 — func (d *DB) ClaimDreamerPass(ctx context.Context, taskID int64) (*DreamerClaim, error)
- DreamerWriteback · struct · L230-L239 — DreamerWriteback
- validateDreamerWritebacks · function · L241-L257 — func validateDreamerWritebacks(payload json.RawMessage, writebacks []DreamerWriteback) error
- loadDreamerIntentSummaries · function · L259-L274 — func loadDreamerIntentSummaries(ctx context.Context, tx *sql.Tx, expID int64) (map[string]struct{}, error)
- insertDreamerWritebacks · function · L280-L350 — func insertDreamerWritebacks(ctx context.Context, tx *sql.Tx, expID int64, writebacks []DreamerWriteback, recordIDs []int64) error
- PublishDreamerPass · method · L357-L450 — func (d *DB) PublishDreamerPass(ctx context.Context, c DreamerClaim, next int64, hash string, payload json.RawMessage, writebacks []DreamerWriteback) (bool, error)
- FinishDreamerAttempt · method · L454-L474 — func (d *DB) FinishDreamerAttempt(ctx context.Context, c DreamerClaim, code string) error
