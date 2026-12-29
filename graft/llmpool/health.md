# llmpool/health.go

- State · struct · L25-L31 — State
- Open · method · L34-L34 — func (s State) Open() bool
- Registry · struct · L45-L61 — Registry
- SetPolicy · method · L67-L71 — func (r *Registry) SetPolicy(softTrip int, cooldown time.Duration)
- tripAfter · method · L75-L80 — func (r *Registry) tripAfter() int
- coolFor · method · L84-L92 — func (r *Registry) coolFor(trips int) time.Duration
- NewRegistry · function · L95-L97 — func NewRegistry(persist func(id int64, st State), forget func(id int64)) *Registry
- Restore · method · L100-L105 — func (r *Registry) Restore(id int64, st State)
- Get · method · L108-L115 — func (r *Registry) Get(id int64) State
- IsOpen · method · L118-L118 — func (r *Registry) IsOpen(id int64) bool
- Pass · method · L122-L133 — func (r *Registry) Pass(id int64)
- Trip · method · L139-L161 — func (r *Registry) Trip(id int64, errMsg string, hard bool) (tripped bool)
- RecordCall · method · L183-L216 — func (r *Registry) RecordCall(ctx context.Context, id int64, stream, committed bool, err error) (tripped bool, errMsg string)
- Reset · method · L219-L226 — func (r *Registry) Reset(id int64)
- Snapshot · method · L229-L237 — func (r *Registry) Snapshot() map[int64]State
