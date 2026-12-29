# traffic/task_scope.go

- TaskScope · type · L14-L14 — TaskScope func(context.Context) []int64
- positiveTaskIDs · function · L18-L29 — func positiveTaskIDs(ids []int64) []int64
- taskFilterSQL · function · L33-L44 — func taskFilterSQL(column string, taskIDs []int64) (string, []any)
- scopeTaskIDs · method · L46-L55 — func (t *Traffic) scopeTaskIDs(scope TaskScope, ctx context.Context) ([]int64, error)
- checkExchangeTask · method · L57-L78 — func (t *Traffic) checkExchangeTask(ctx context.Context, id string, taskIDs []int64) error
- checkExchangeIDsTasks · method · L80-L90 — func (t *Traffic) checkExchangeIDsTasks(ctx context.Context, ids []string, taskIDs []int64) error
- checkBlobTask · method · L92-L105 — func (t *Traffic) checkBlobTask(ctx context.Context, hash string, taskIDs []int64) error
