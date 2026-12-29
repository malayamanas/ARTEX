# db/task_scope_egress.go

- egressExecer · interface · L10-L12 — egressExecer
- ScopeEgress · struct · L15-L18 — ScopeEgress
- snapshotCompanyEgress · function · L47-L53 — func snapshotCompanyEgress(ex egressExecer, taskID int64, companyIDs []int64) error
- CompanyEgressForTask · method · L57-L59 — func (d *DB) CompanyEgressForTask(taskID, companyID int64) ([]ScopeEgress, error)
- CompanyEgressForTaskContext · method · L63-L84 — func (d *DB) CompanyEgressForTaskContext(ctx context.Context, taskID, companyID int64) ([]ScopeEgress, error)
- TaskEgressGrants · method · L95-L97 — func (d *DB) TaskEgressGrants(taskID int64) ([]ScopeEgress, error)
- TaskEgressGrantsContext · method · L101-L189 — func (d *DB) TaskEgressGrantsContext(ctx context.Context, taskID int64) ([]ScopeEgress, error)
