# traffic/wire_hints.go

- hintTracker · struct · L29-L34 — hintTracker
- hintPage · struct · L36-L36 — hintPage
- hintRun · struct · L38-L41 — hintRun
- hintState · struct · L43-L48 — hintState
- newHintTracker · function · L50-L52 — func newHintTracker() *hintTracker
- runLocked · method · L54-L62 — func (h *hintTracker) runLocked(taskID string, intentID int64) *hintState
- forgetIntent · method · L64-L71 — func (h *hintTracker) forgetIntent(taskID string, intentID int64)
- makeRoom · function · L74-L82 — func makeRoom[K comparable, V any](m map[K]V, key K, limit int)
- tellLocked · method · L85-L89 — func (h *hintTracker) tellLocked(g *BashLoopGuard, r *hintState, taskID, callToken, key, text string)
- ObserveBashCommand · method · L135-L160 — func (t *Traffic) ObserveBashCommand(call *BashLoopCall, command string)
- handmadeFraming · function · L164-L180 — func handmadeFraming(command string) string
- framingConflict · function · L184-L186 — func framingConflict(head string, encoding, length *regexp.Regexp) bool
- observeHints · method · L190-L257 — func (t *Traffic) observeHints(id, taskID, callToken string, rq requestView, rs responseView)
- hintPayload · function · L261-L270 — func hintPayload(rq requestView) bool
- setParallel · method · L272-L276 — func (c *BashLoopCall) setParallel(on bool)
- countSent · method · L280-L293 — func (g *BashLoopGuard) countSent(taskID, callToken string, sent uint64) int
- signalNextSteps · function · L296-L310 — func signalNextSteps(signals []PassiveSignal) []string
