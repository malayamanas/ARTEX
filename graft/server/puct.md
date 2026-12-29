# server/puct.go

- claimPuct · method · L32-L94 — func (e *Engine) claimPuct(t *Task, name string, hold *banHold, high []string) (*db.Node, string, time.Time)
- puctPaths · method · L98-L133 — func (e *Engine) puctPaths(t *Task, intents []*db.Node) []db.PuctPath
- recordPuct · method · L137-L146 — func (e *Engine) recordPuct(t *Task, name string, intent *db.Node, token, state string)
- puctSignalsOf · method · L148-L152 — func (e *Engine) puctSignalsOf(taskID string) []db.PuctSignal
- taskPuctSignals · method · L155-L157 — func (e *Engine) taskPuctSignals(taskID int64) []db.PuctSignal
- notePuctSignals · method · L163-L172 — func (s *Server) notePuctSignals(signals func(int64) []agent.PassiveSignalSummary) func(int64) []agent.PassiveSignalSummary
- jepaPuctSignals · method · L176-L209 — func (m *Manager) jepaPuctSignals(taskID int64) []db.PuctSignal
- puctLabel · function · L212-L212 — func puctLabel(a *db.Asset) string
