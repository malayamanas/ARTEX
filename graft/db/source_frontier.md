# db/source_frontier.go

- SourceFrontierCell · struct · L18-L24 — SourceFrontierCell
- normalizeSourceFrontierCells · function · L29-L74 — func normalizeSourceFrontierCells(cells []SourceFrontierCell) ([]SourceFrontierCell, bool, error)
- cellKey · struct · L30-L30 — cellKey
- markCellInSource · function · L78-L83 — func markCellInSource(tx *sql.Tx, taskID int64, c SourceFrontierCell) error
- IngestSourceSurfaceCells · method · L91-L204 — func (s *AssetStore) IngestSourceSurfaceCells(taskID int64, targetHost string, cells []SourceFrontierCell, evidence string, candidatesOmitted bool) (added, ledgerAdded int, frontierFull, omitted bool, err error)
- CoverageFrontierFull · method · L208-L217 — func (s *AssetStore) CoverageFrontierFull(taskID int64) (bool, error)
