# sidequestion/capture.go

- Parent · struct · L18-L23 — Parent
- Key · method · L25-L33 — func (p Parent) Key() string
- Model · struct · L36-L44 — Model
- Snapshot · struct · L46-L53 — Snapshot
- CloneRequest · function · L55-L63 — func CloneRequest(req llm.CompletionRequest) (llm.CompletionRequest, error)
- Publisher · type · L65-L65 — Publisher func(Snapshot)
- publisherKey · struct · L66-L66 — publisherKey
- captureKey · struct · L67-L67 — captureKey
- attemptKey · struct · L68-L68 — attemptKey
- WithPublisher · function · L70-L72 — func WithPublisher(ctx context.Context, publish Publisher) context.Context
- Capture · struct · L74-L81 — Capture
- Attach · function · L85-L105 — func Attach(ctx context.Context, parent Parent, deps harness.QueryDeps, provider llm.Provider) (context.Context, harness.QueryDeps)
- save · method · L107-L118 — func (c *Capture) save(req llm.CompletionRequest, model Model)
- Finish · function · L122-L140 — func Finish(ctx context.Context, messages []llm.Message)
- boundProvider · struct · L142-L145 — boundProvider
- Bind · function · L148-L148 — func Bind(inner llm.Provider, model Model) llm.Provider
- Stream · method · L150-L184 — func (p *boundProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L186-L197 — func (p *boundProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
