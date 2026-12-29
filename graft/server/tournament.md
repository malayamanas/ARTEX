# server/tournament.go

- tournamentBranches · method · L34-L52 — func (e *Engine) tournamentBranches(ctx context.Context, t *Task) int
- tournamentSize · function · L54-L62 — func tournamentSize(setting string) int
- branchProfile · function · L65-L77 — func branchProfile(intent *db.Node) (setting, branch string)
- openTournament · method · L83-L113 — func (e *Engine) openTournament(ctx context.Context, t *Task) bool
- tournamentObjective · method · L117-L158 — func (e *Engine) tournamentObjective(ctx context.Context, t *Task) (objective *db.Node, summary, reason string, err error)
- planningStuck · function · L162-L169 — func planningStuck(ctx context.Context, t *Task) (bool, error)
- tournamentRefused · method · L173-L211 — func (e *Engine) tournamentRefused(ctx context.Context, t *Task, objective *db.Node, summary string, assets []int64) error
- settleTournaments · method · L218-L240 — func (e *Engine) settleTournaments(t *Task)
- traceTournament · method · L242-L245 — func (e *Engine) traceTournament(t *Task, node int64, summary string)
