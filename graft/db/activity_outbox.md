# db/activity_outbox.go

- activityOutboxPayload · struct · L19-L22 — activityOutboxPayload
- marshalActivity · function · L24-L26 — func marshalActivity(a Activity) ([]byte, error)
- unmarshalActivity · function · L28-L36 — func unmarshalActivity(raw []byte) (Activity, error)
- EnqueueActivity · method · L39-L49 — func (s *ExplorationStore) EnqueueActivity(a Activity, cause string) error
- FlushActivityOutbox · method · L55-L57 — func (s *ExplorationStore) FlushActivityOutbox() (int, error)
- FlushActivityOutboxContext · method · L62-L93 — func (s *ExplorationStore) FlushActivityOutboxContext(ctx context.Context) (int, error)
- replayActivityOutboxRow · method · L95-L148 — func (s *ExplorationStore) replayActivityOutboxRow(ctx context.Context, id int64) (bool, error)
