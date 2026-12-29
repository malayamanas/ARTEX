# db/task_intercept.go

- TaskInterceptRuleInput · struct · L10-L16 — TaskInterceptRuleInput
- scanTaskInterceptRule · function · L20-L24 — func scanTaskInterceptRule(row interface{ Scan(...any) error }) (AssetInterceptRule, error)
- ListTaskInterceptRules · method · L29-L31 — func (s *AssetStore) ListTaskInterceptRules(taskID int64) ([]AssetInterceptRule, error)
- ListTaskInterceptRulesContext · method · L35-L56 — func (s *AssetStore) ListTaskInterceptRulesContext(ctx context.Context, taskID int64) ([]AssetInterceptRule, error)
- TaskInterceptRulesSplit · method · L60-L62 — func (s *AssetStore) TaskInterceptRulesSplit(taskID int64) (block, allow []AssetInterceptRule, err error)
- TaskInterceptRulesSplitContext · method · L66-L79 — func (s *AssetStore) TaskInterceptRulesSplitContext(ctx context.Context, taskID int64) (block, allow []AssetInterceptRule, err error)
- normalizeRuleAction · function · L81-L86 — func normalizeRuleAction(action string) string
- CreateTaskInterceptRule · method · L89-L96 — func (s *AssetStore) CreateTaskInterceptRule(taskID int64, action, kind, pattern, note string, enabled bool) (AssetInterceptRule, error)
- UpdateTaskInterceptRule · method · L100-L108 — func (s *AssetStore) UpdateTaskInterceptRule(taskID, ruleID int64, action, kind, pattern, note string, enabled bool) (AssetInterceptRule, error)
- DeleteTaskInterceptRule · method · L111-L118 — func (s *AssetStore) DeleteTaskInterceptRule(taskID, ruleID int64) (bool, error)
- ToggleTaskInterceptRule · method · L121-L124 — func (s *AssetStore) ToggleTaskInterceptRule(taskID, ruleID int64, enabled bool) error
- insertTaskInterceptRules · function · L128-L137 — func insertTaskInterceptRules(tx scopeQuerier, taskID int64, rules []TaskInterceptRuleInput) error
