# db/intercept_detail.go

- InterceptContextEntry · struct · L12-L19 — InterceptContextEntry
- InterceptAudit · struct · L23-L62 — InterceptAudit
- JudgeAnswer · struct · L66-L70 — JudgeAnswer
- InterceptTarget · struct · L74-L96 — InterceptTarget
- InterceptDetail · struct · L98-L101 — InterceptDetail
- GetInterceptDetail · method · L103-L105 — func (d *DB) GetInterceptDetail(id int64) (*InterceptDetail, error)
- GetInterceptDetailContext · method · L109-L132 — func (d *DB) GetInterceptDetailContext(ctx context.Context, id int64) (*InterceptDetail, error)
- ResolveIntercept · method · L138-L140 — func (d *DB) ResolveIntercept(id int64, status, action, reason, decidedBy string) (bool, error)
- ResolveInterceptContext · method · L144-L146 — func (d *DB) ResolveInterceptContext(ctx context.Context, id int64, status, action, reason, decidedBy string) (bool, error)
- ResolveInterceptBy · method · L152-L154 — func (d *DB) ResolveInterceptBy(id int64, status, action, reason, decidedBy, approver, remoteAddr string) (bool, error)
- ResolveInterceptByContext · method · L158-L165 — func (d *DB) ResolveInterceptByContext(ctx context.Context, id int64, status, action, reason, decidedBy, approver, remoteAddr string) (bool, error)
- execContexter · interface · L167-L169 — execContexter
- resolveIntercept · function · L173-L204 — func resolveIntercept(q egressExecer, id int64, status, action, reason, decidedBy, approver, remoteAddr string) (bool, error)
- resolveInterceptContext · function · L206-L237 — func resolveInterceptContext(ctx context.Context, q execContexter, id int64, status, action, reason, decidedBy, approver, remoteAddr string) (bool, error)
- CompleteIntercept · method · L241-L254 — func (d *DB) CompleteIntercept(id int64, runID, toolUseID, status, output string, truncated bool) error
