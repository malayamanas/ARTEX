# db/planner_focus.go

- PlanningGoals · method · L10-L12 — func (s *ExplorationStore) PlanningGoals(limit int) ([]*Node, error)
- PlanningGoalsContext · method · L14-L24 — func (s *ExplorationStore) PlanningGoalsContext(ctx context.Context, limit int) ([]*Node, error)
- PlanningGoalCounts · method · L26-L29 — func (s *ExplorationStore) PlanningGoalCounts(ctx context.Context) (total, open int, err error)
- PlanningContinuations · method · L34-L68 — func (s *ExplorationStore) PlanningContinuations(ctx context.Context, before int64, limit int, q string) (nodes []*Node, total int, more bool, err error)
