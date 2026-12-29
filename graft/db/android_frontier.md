# db/android_frontier.go

- ClampCoverageField · function · L19-L34 — func ClampCoverageField(s string, max int) string
- AndroidFrontierCell · struct · L55-L62 — AndroidFrontierCell
- IngestAndroidSurfaceCells · method · L78-L221 — func (s *AssetStore) IngestAndroidSurfaceCells(taskID int64, pkg string, cells []AndroidFrontierCell, evidence string, candidatesOmitted bool) (added, ledgerAdded int, capped bool, err error)
- cellKey · struct · L98-L98 — cellKey
- MarkCoverageCandidatesOmitted · method · L226-L232 — func (s *AssetStore) MarkCoverageCandidatesOmitted(taskID int64) error
