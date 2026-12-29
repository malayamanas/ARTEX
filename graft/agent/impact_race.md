# agent/impact_race.go

- raceAttempt · struct · L26-L34 — raceAttempt
- raceBatch · struct · L36-L39 — raceBatch
- raceRegistry · struct · L41-L44 — raceRegistry
- add · method · L48-L67 — func (r *raceRegistry) add(b *raceBatch)
- find · method · L70-L79 — func (r *raceRegistry) find(task, exchangeID string) *raceBatch
- DropRaceBatches · function · L82-L87 — func DropRaceBatches(taskID int64)
- newRaceBatch · function · L94-L119 — func newRaceBatch(task string, requests []wire.RawHTTPRequest, attempts []wire.RawHTTPResult) *raceBatch
- refusedBySecond · function · L123-L125 — func refusedBySecond(status int) bool
- wonTwice · method · L132-L156 — func (b *raceBatch) wonTwice(cited string, controlRefused func(exchangeID string) bool) bool
- key · struct · L133-L136 — key
- wonOnce · method · L162-L173 — func (b *raceBatch) wonOnce() bool
