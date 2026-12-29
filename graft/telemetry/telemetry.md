# telemetry/telemetry.go

- activeTracer · struct · L36-L36 — activeTracer
- Init · function · L44-L80 — func Init(ctx context.Context, serviceVersion string) (shutdown func(context.Context) error, err error)
- configured · function · L83-L89 — func configured() bool
- SetTracerProvider · function · L95-L102 — func SetTracerProvider(tp trace.TracerProvider) (restore func())
- Enabled · function · L105-L105 — func Enabled() bool
- Tracer · function · L109-L114 — func Tracer() trace.Tracer
- ContentMode · type · L117-L117 — ContentMode int
- ContentModeFromEnv · function · L130-L137 — func ContentModeFromEnv() ContentMode
- CaptureReasoning · function · L142-L145 — func CaptureReasoning() bool
