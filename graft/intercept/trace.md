# intercept/trace.go

- traceKey · struct · L24-L24 — traceKey
- callKey · struct · L25-L25 — callKey
- completion · type · L26-L26 — completion func(status, output string, truncated bool)
- tracedCall · struct · L28-L34 — tracedCall
- Trace · struct · L39-L47 — Trace
- WithTrace · function · L49-L56 — func WithTrace(ctx context.Context, user string, prior []db.InterceptContextEntry) (context.Context, *Trace)
- append · method · L58-L68 — func (t *Trace) append(e db.InterceptContextEntry)
- Append · method · L70-L74 — func (t *Trace) Append(e db.InterceptContextEntry)
- Start · method · L76-L85 — func (t *Trace) Start(id, tool string, input []byte)
- WithCall · function · L89-L115 — func WithCall(ctx context.Context, tool string, input []byte) context.Context
- bind · method · L117-L123 — func (t *Trace) bind(id string, f completion)
- Complete · method · L125-L139 — func (t *Trace) Complete(id, output string, isError bool)
- Finish · method · L143-L153 — func (t *Trace) Finish()
- auditFor · function · L155-L182 — func auditFor(ctx context.Context, dec Decision, input []byte, status string) *db.InterceptAudit
- bindResult · method · L184-L192 — func (i *Interceptor) bindResult(ctx context.Context, id int64, audit *db.InterceptAudit)
- digestInput · function · L194-L205 — func digestInput(input []byte) string
- digestBytes · function · L209-L212 — func digestBytes(input []byte) string
- bounded · function · L214-L223 — func bounded(s string, limit int) (string, bool)
