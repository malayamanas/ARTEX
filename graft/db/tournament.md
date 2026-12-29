# db/tournament.go

- StalledObjective · method · L31-L47 — func (s *ExplorationStore) StalledObjective(ctx context.Context) (*Node, error)
- TournamentObjective · method · L50-L68 — func (s *ExplorationStore) TournamentObjective(ctx context.Context, id int64) (*Node, error)
- UntriedCapabilities · method · L74-L102 — func (s *ExplorationStore) UntriedCapabilities(ctx context.Context, upTo int64) ([]int64, error)
- OpenTournament · method · L108-L156 — func (s *ExplorationStore) OpenTournament(ctx context.Context, objective *Node, summary string, assets []int64, n int) ([]int64, error)
- BranchReported · method · L164-L241 — func (s *ExplorationStore) BranchReported(ctx context.Context, intentID, findingID int64, answered ...string) (bool, error)
- TournamentResult · struct · L244-L248 — TournamentResult
- SettleTournaments · method · L265-L359 — func (s *ExplorationStore) SettleTournaments(ctx context.Context, remarks []string) (decided []TournamentResult, halted []int64, err error)
