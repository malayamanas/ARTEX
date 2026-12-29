# agent/tournament.go

- branchPayload · struct · L25-L28 — branchPayload
- branchOf · function · L30-L36 — func branchOf(intent *db.Node) (branchPayload, bool)
- BranchName · function · L39-L45 — func BranchName(intent *db.Node) string
- lostBranch · function · L48-L51 — func lostBranch(intent *db.Node) bool
- branchAngle · function · L55-L61 — func branchAngle(intent *db.Node) string
- describeBranch · function · L65-L73 — func describeBranch(m, p map[string]any)
- FindingDoubts · function · L77-L77 — func FindingDoubts() []string
- CheckTournamentObjective · function · L82-L102 — func CheckTournamentObjective(ctx context.Context, ts *db.ExplorationStore, summary string, assets, parents []int64) error
- finishReport · function · L107-L123 — func finishReport(ctx context.Context) (context.Context, func())
- CapabilityObjective · function · L128-L155 — func CapabilityObjective(ts *db.ExplorationStore, untried []int64) (id int64, summary string, err error)
