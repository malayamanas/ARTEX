# jepa/cells.go

- cellKey · struct · L64-L68 — cellKey
- scopeKey · struct · L71-L74 — scopeKey
- cell · struct · L76-L82 — cell
- scope · struct · L84-L88 — scope
- Counters · struct · L91-L98 — Counters
- Calibration · struct · L102-L112 — Calibration
- add · method · L114-L134 — func (c *Calibration) add(out Outcome, noop, blocked bool)
- Delta · struct · L137-L140 — Delta
- plus · method · L143-L160 — func (d Delta) plus(o Delta) Delta
- taskState · struct · L162-L169 — taskState
- newTaskState · function · L171-L173 — func newTaskState() *taskState
- gateInput · struct · L176-L182 — gateInput
- blank · function · L185-L190 — func blank(key cellKey, tier int) Observation
- step · method · L195-L254 — func (st *taskState) step(key cellKey, sh Shape, status, tier int, block string) (prev, next Observation, noop bool, in gateInput, c *cell)
- hold · method · L262-L289 — func (st *taskState) hold(key cellKey, c *cell, in gateInput, now time.Time) string
- spend · method · L293-L299 — func (st *taskState) spend(key cellKey, c *cell, now time.Time)
