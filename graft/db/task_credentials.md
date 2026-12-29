# db/task_credentials.go

- TaskCredential · struct · L18-L28 — TaskCredential
- TaskCredentialInput · struct · L33-L39 — TaskCredentialInput
- normalize · method · L46-L61 — func (in TaskCredentialInput) normalize() (TaskCredentialInput, error)
- UpsertTaskCredential · method · L67-L94 — func (d *DB) UpsertTaskCredential(taskID int64, in TaskCredentialInput) (TaskCredential, error)
- upsertTaskCredential · function · L96-L141 — func upsertTaskCredential(ctx context.Context, q sqlExecQuerier, taskID int64, in TaskCredentialInput) (TaskCredential, error)
- TaskCredentials · method · L145-L147 — func (d *DB) TaskCredentials(taskID int64) ([]TaskCredential, error)
- TaskCredentialsContext · method · L149-L169 — func (d *DB) TaskCredentialsContext(ctx context.Context, taskID int64) ([]TaskCredential, error)
- DeleteTaskCredential · method · L174-L197 — func (d *DB) DeleteTaskCredential(taskID, id int64) error
- UpsertTaskCredential · method · L202-L204 — func (s *ExplorationStore) UpsertTaskCredential(taskID int64, in TaskCredentialInput) (TaskCredential, error)
- TaskCredentials · method · L206-L208 — func (s *ExplorationStore) TaskCredentials(taskID int64) ([]TaskCredential, error)
