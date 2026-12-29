# db/coverage_methods.go

- methodVector · function · L21-L26 — func methodVector(s string) string
- CoverageMethodVector · function · L31-L36 — func CoverageMethodVector(method, riskArea string) string
- isMethodScopedRiskArea · function · L38-L44 — func isMethodScopedRiskArea(riskArea string) bool
- SplitMethodSurface · function · L48-L57 — func SplitMethodSurface(surface string) (rest, vector string)
- seedFrontierMatrix · method · L62-L98 — func (s *AssetStore) seedFrontierMatrix(taskID int64, surfaces []frontierSurface, riskAreas []string) (int, bool, error)
- surfacesWithMethods · method · L102-L131 — func (s *AssetStore) surfacesWithMethods(surfaces []frontierSurface) ([]frontierSurface, error)
- settleSharedMethodCells · method · L138-L187 — func (s *AssetStore) settleSharedMethodCells(taskID int64, deleteLegacyUntested bool) error
- OpenCoverageMethods · method · L194-L196 — func (s *AssetStore) OpenCoverageMethods(taskID int64, surface, riskArea string) ([]string, error)
- OpenCoverageMethodsContext · method · L198-L212 — func (s *AssetStore) OpenCoverageMethodsContext(ctx context.Context, taskID int64, surface, riskArea string) ([]string, error)
- expandMethodEntries · function · L217-L241 — func expandMethodEntries(ctx context.Context, q contextQuerier, taskID int64, entries []CoverageEntry) ([]CoverageEntry, error)
- methodVectorsOf · function · L243-L245 — func methodVectorsOf(ctx context.Context, q contextQuerier, taskID int64, surface, riskArea string) ([]string, error)
- closesCoverage · function · L248-L254 — func closesCoverage(outcome string) bool
- leavesFrontierAlone · function · L259-L271 — func leavesFrontierAlone(ctx context.Context, q contextQuerier, taskID int64, e CoverageEntry) (bool, error)
