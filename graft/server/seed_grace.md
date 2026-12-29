# server/seed_grace.go

- seedGrace · struct · L14-L20 — seedGrace
- newSeedGrace · function · L24-L33 — func newSeedGrace(d time.Duration, wake func()) *seedGrace
- notify · method · L35-L43 — func (g *seedGrace) notify()
- endSeedGrace · method · L46-L50 — func (t *Task) endSeedGrace()
- close · method · L54-L65 — func (g *seedGrace) close()
- seedGraceLeft · function · L69-L79 — func seedGraceLeft(ctx context.Context, t *Task, claimedAt time.Time) time.Duration
