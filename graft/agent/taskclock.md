# agent/taskclock.go

- TaskClock · struct · L12-L16 — TaskClock
- taskClockKey · struct · L18-L18 — taskClockKey
- seedBudgetCapKey · struct · L19-L19 — seedBudgetCapKey
- seedWriteNotifyKey · struct · L20-L20 — seedWriteNotifyKey
- WithTaskClock · function · L23-L25 — func WithTaskClock(ctx context.Context, tc TaskClock) context.Context
- taskClockFrom · function · L28-L33 — func taskClockFrom(ctx context.Context) TaskClock
- WithSeedBudgetCap · function · L38-L43 — func WithSeedBudgetCap(ctx context.Context, capDur time.Duration) context.Context
- seedBudgetCapFrom · function · L45-L50 — func seedBudgetCapFrom(ctx context.Context) time.Duration
- WithSeedWriteNotify · function · L55-L60 — func WithSeedWriteNotify(ctx context.Context, fn func()) context.Context
- seedWriteNotifyFrom · function · L62-L67 — func seedWriteNotifyFrom(ctx context.Context) func()
- SeedIntentBudget · function · L83-L102 — func SeedIntentBudget(taskTimeoutSeconds int, workerRunTimeout time.Duration) time.Duration
- clampMaxDuration · function · L110-L124 — func clampMaxDuration(deadlineUnix int64, ownBudget time.Duration) (eff time.Duration, clamped bool)
- plannerTimeBudgetBlockNow · function · L126-L128 — func plannerTimeBudgetBlockNow(tc TaskClock) string
- plannerTimeBudgetBlock · function · L130-L145 — func plannerTimeBudgetBlock(tc TaskClock, now time.Time) string
