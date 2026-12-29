# db/coverage_epochs.go

- coverageEpochs · struct · L38-L43 — coverageEpochs
- coverageEpochKey · function · L45-L45 — func coverageEpochKey(taskID int64) string
- last · method · L47-L52 — func (e coverageEpochs) last() int64
- late · method · L56-L56 — func (e coverageEpochs) late(id int64) bool
- next · method · L61-L71 — func (e coverageEpochs) next(inputs string, newest int64, open, lateOpen int) coverageEpochs
- advanceCoverageEpoch · method · L76-L118 — func (s *AssetStore) advanceCoverageEpoch(taskID int64, riskAreas []string) error
- readCoverageEpochs · function · L120-L136 — func readCoverageEpochs(q interface { QueryRow(query string, args ...any) *sql.Row }, taskID int64) (coverageEpochs, error)
- ResetCoverageEpochs · method · L140-L142 — func (d *DB) ResetCoverageEpochs(taskID int64) error
- ResetCoverageEpochsTx · function · L146-L148 — func ResetCoverageEpochsTx(tx *sql.Tx, taskID int64) error
- lockTaskForEpochs · function · L154-L157 — func lockTaskForEpochs(tx *sql.Tx, taskID int64) error
- deleteCoverageEpochs · function · L159-L164 — func deleteCoverageEpochs(q interface { Exec(query string, args ...any) (sql.Result, error) }, taskID int64) error
- CoverageResidual · struct · L167-L174 — CoverageResidual
- ResidualCell · struct · L177-L180 — ResidualCell
- CoverageResidual · method · L184-L200 — func (s *AssetStore) CoverageResidual(taskID int64) (*CoverageResidual, error)
- coverageResidualEntries · method · L207-L240 — func (s *AssetStore) coverageResidualEntries(taskID int64) ([]CoverageEntry, error)
- buildCoverageResidual · function · L242-L270 — func buildCoverageResidual(rep *CoverageFrontierReport, entries []CoverageEntry, hasAccount, finished bool) *CoverageResidual
- needsAccount · function · L274-L280 — func needsAccount(riskArea string) bool
- saysMissingAuth · function · L293-L295 — func saysMissingAuth(text string) bool
