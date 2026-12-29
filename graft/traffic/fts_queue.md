# traffic/fts_queue.go

- ftsJob · struct · L33-L37 — ftsJob
- ftsQueue · struct · L44-L53 — ftsQueue
- newFTSQueue · function · L55-L60 — func newFTSQueue(t *Traffic) *ftsQueue
- resume · method · L63-L83 — func (q *ftsQueue) resume()
- add · method · L85-L94 — func (q *ftsQueue) add(j ftsJob)
- wait · method · L98-L119 — func (q *ftsQueue) wait()
- close · method · L123-L129 — func (q *ftsQueue) close()
- run · method · L131-L152 — func (q *ftsQueue) run()
- take · method · L156-L165 — func (q *ftsQueue) take() []ftsJob
- index · method · L170-L182 — func (q *ftsQueue) index(jobs ...ftsJob)
- indexBatch · method · L184-L205 — func (q *ftsQueue) indexBatch(jobs []ftsJob) error
