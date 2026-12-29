# agent/providerstop.go

- IsRefusalStop · function · L15-L17 — func IsRefusalStop(stopReason string) bool
- stopTracker · struct · L22-L25 — stopTracker
- set · method · L27-L31 — func (t *stopTracker) set(stopReason string)
- get · method · L33-L37 — func (t *stopTracker) get() string
- stopTrackerKey · struct · L39-L39 — stopTrackerKey
- WithStopTracker · function · L44-L48 — func WithStopTracker(ctx context.Context) context.Context
- LastStopReason · function · L52-L57 — func LastStopReason(ctx context.Context) string
