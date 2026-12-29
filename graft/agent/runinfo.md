# agent/runinfo.go

- RunInfo · struct · L19-L26 — RunInfo
- explorationID · function · L30-L35 — func explorationID(ts *db.ExplorationStore) int64
- runInfoKey · struct · L37-L37 — runInfoKey
- WithRunInfo · function · L40-L42 — func WithRunInfo(ctx context.Context, ri RunInfo) context.Context
- RunInfoFrom · function · L45-L50 — func RunInfoFrom(ctx context.Context) RunInfo
- SourceTasksFrom · function · L56-L59 — func SourceTasksFrom(ctx context.Context) []int64
- WithSourceTasks · function · L63-L68 — func WithSourceTasks(ctx context.Context, ids []int64) context.Context
- sourceTasksKey · struct · L70-L70 — sourceTasksKey
- trafficTaskIDKey · struct · L72-L72 — trafficTaskIDKey
- WithTrafficTaskID · function · L78-L84 — func WithTrafficTaskID(ctx context.Context, taskID string) context.Context
- TrafficTaskIDFrom · function · L88-L94 — func TrafficTaskIDFrom(ctx context.Context) string
