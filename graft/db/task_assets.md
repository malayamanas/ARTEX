# db/task_assets.go

- TaskAssetMutation · struct · L27-L31 — TaskAssetMutation
- TaskAssetScopeMutation · struct · L36-L42 — TaskAssetScopeMutation
- IntentAsset · struct · L45-L55 — IntentAsset
- normalizeTaskAssetIDs · function · L57-L77 — func normalizeTaskAssetIDs(ids []int64) ([]int64, error)
- normalizeTaskAssetSource · function · L79-L89 — func normalizeTaskAssetSource(source, summary string) (string, string, error)
- SetTaskAssetSource · method · L93-L128 — func (s *AssetStore) SetTaskAssetSource(taskID, assetID int64, source, summary string, sourceNodeID *int64) error
- RegisterTaskAssetScopes · method · L133-L256 — func (s *AssetStore) RegisterTaskAssetScopes(taskID int64, inputs []ScopeInput) (TaskAssetScopeMutation, error)
- AttachAssetsToTask · method · L260-L317 — func (s *AssetStore) AttachAssetsToTask(taskID int64, assetIDs []int64, sourceSummary string) (TaskAssetMutation, error)
- DetachAssetFromTask · method · L321-L337 — func (s *AssetStore) DetachAssetFromTask(taskID, assetID int64) (bool, error)
- hydrateTaskAssetSources · method · L339-L374 — func (s *AssetStore) hydrateTaskAssetSources(taskID int64, assets []*Asset) error
- IntentAssets · method · L379-L430 — func (s *AssetStore) IntentAssets(taskID int64) ([]IntentAsset, error)
