# db/asset_intercept.go

- AssetInterceptRule · struct · L12-L24 — AssetInterceptRule
- scanAssetInterceptRule · function · L28-L32 — func scanAssetInterceptRule(row interface{ Scan(...any) error }) (AssetInterceptRule, error)
- ListAssetInterceptRules · method · L35-L37 — func (d *DB) ListAssetInterceptRules() ([]AssetInterceptRule, error)
- ListAssetInterceptRulesContext · method · L41-L59 — func (d *DB) ListAssetInterceptRulesContext(ctx context.Context) ([]AssetInterceptRule, error)
- CreateAssetInterceptRule · method · L62-L69 — func (d *DB) CreateAssetInterceptRule(kind, pattern, note string, enabled bool) (AssetInterceptRule, error)
- UpdateAssetInterceptRule · method · L72-L80 — func (d *DB) UpdateAssetInterceptRule(id int64, kind, pattern, note string, enabled bool) (AssetInterceptRule, error)
- DeleteAssetInterceptRule · method · L83-L86 — func (d *DB) DeleteAssetInterceptRule(id int64) error
- ToggleAssetInterceptRule · method · L89-L92 — func (d *DB) ToggleAssetInterceptRule(id int64, enabled bool) error
