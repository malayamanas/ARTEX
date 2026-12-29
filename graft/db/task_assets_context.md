# db/task_assets_context.go

- ListTaskScopeWithSources · method · L215-L241 — func (s *AssetStore) ListTaskScopeWithSources(taskID int64) ([]TaskScope, error)
- TaskCoverageWithSources · method · L249-L257 — func (s *AssetStore) TaskCoverageWithSources(taskID int64) (*Coverage, error)
- ListUntestedAssetsWithSources · method · L261-L287 — func (s *AssetStore) ListUntestedAssetsWithSources(taskID int64, typ string, limit, offset int) ([]CoverageAsset, int, error)
- HostsByTaskWithSources · method · L294-L343 — func (s *AssetStore) HostsByTaskWithSources(taskID int64) ([]string, error)
