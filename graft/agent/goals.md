# agent/goals.go

- GoalSpec · struct · L72-L75 — GoalSpec
- DecomposeGoals · function · L120-L122 — func DecomposeGoals(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, emit func(db.Activity)) ([]GoalSpec, error)
- DecomposeGoalsWithProvider · function · L129-L236 — func DecomposeGoalsWithProvider(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, nonStreaming bool, maxTokens int, verificationGuidance string, emit func(db.Activity)) ([]GoalSpec, error)
- existingGoalIDs · function · L238-L248 — func existingGoalIDs(ts *db.ExplorationStore) (map[int64]struct{}, error)
- readNewGoals · function · L250-L270 — func readNewGoals(ts *db.ExplorationStore, before map[int64]struct{}) ([]GoalSpec, error)
