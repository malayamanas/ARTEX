# agent/path_access.go

- pathScopeStore · interface · L23-L28 — pathScopeStore
- newPathReviewToken · function · L30-L36 — func newPathReviewToken() (string, error)
- pathAccess · method · L43-L56 — func (t *ToolSet) pathAccess() actool.CoreTool
- pathAccessRowResult · function · L58-L82 — func pathAccessRowResult(policy landlock.Policy, result map[string]any, clean string, row db.TaskPathScope) (actool.Result, error)
- pathAccessArgs · struct · L84-L88 — pathAccessArgs
- validatePathAccessJSONFields · function · L94-L129 — func validatePathAccessJSONFields(in []byte) error
- declarePathAccess · function · L131-L285 — func declarePathAccess(ctx context.Context, taskID int64, store pathScopeStore, in json.RawMessage) (actool.Result, error)
