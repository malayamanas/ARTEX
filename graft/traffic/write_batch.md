# traffic/write_batch.go

- recording · struct · L17-L23 — recording
- writeQueue · struct · L27-L31 — writeQueue
- write · method · L37-L53 — func (t *Traffic) write(place func(), store func(*sql.Tx) error) (uint64, error)
- writeBatch · method · L57-L84 — func (t *Traffic) writeBatch()
- commit · method · L88-L113 — func (t *Traffic) commit(batch ...*recording) (err error)
- writePanic · struct · L115-L115 — writePanic
- Error · method · L117-L117 — func (p *writePanic) Error() string
