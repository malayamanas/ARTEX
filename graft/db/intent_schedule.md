# db/intent_schedule.go

- intentScheduleTime · function · L15-L37 — func intentScheduleTime(payload map[string]any, allowEquivalent bool) (time.Time, bool, error)
- scheduleSecond · function · L39-L46 — func scheduleSecond(due time.Time) int64
- normalizeIntentSchedule · function · L50-L52 — func normalizeIntentSchedule(payload map[string]any) (map[string]any, error)
- canonicalIntentSchedule · function · L54-L79 — func canonicalIntentSchedule(payload map[string]any, allowEquivalent bool) (map[string]any, error)
- storedIntentSchedule · function · L83-L105 — func storedIntentSchedule(raw []byte) (time.Time, bool)
- ReadyFrontier · method · L122-L132 — func (s *ExplorationStore) ReadyFrontier(limit int) ([]*Node, error)
- ClaimNextReadyIntent · method · L139-L154 — func (s *ExplorationStore) ClaimNextReadyIntent(owner string) (*Node, string, error)
- ReadyFrontierAfter · method · L158-L171 — func (s *ExplorationStore) ReadyFrontierAfter(afterPriority int, afterID int64, limit int) ([]*Node, error)
- CountReadyIntents · method · L173-L178 — func (s *ExplorationStore) CountReadyIntents() (int, error)
- HasRunnableOrRunningIntent · method · L182-L184 — func (s *ExplorationStore) HasRunnableOrRunningIntent() (bool, error)
- HasRunnableOrRunningIntentContext · method · L188-L197 — func (s *ExplorationStore) HasRunnableOrRunningIntentContext(ctx context.Context) (bool, error)
