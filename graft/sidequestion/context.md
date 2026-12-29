# sidequestion/context.go

- Memory · struct · L20-L26 — Memory
- ContextInfo · struct · L28-L37 — ContextInfo
- Replay · struct · L42-L46 — Replay
- ContextOptions · struct · L48-L48 — ContextOptions
- contextBuilder · struct · L50-L60 — contextBuilder
- progress · method · L62-L67 — func (b *contextBuilder) progress(phase string)
- save · method · L69-L80 — func (b *contextBuilder) save(ctx context.Context, memory Memory) error
- IsSummaryRequest · function · L88-L90 — func IsSummaryRequest(req llm.CompletionRequest) bool
- summarize · method · L92-L150 — func (b *contextBuilder) summarize(ctx context.Context, prior, text string) (string, error)
- foldHistory · method · L152-L172 — func (b *contextBuilder) foldHistory(ctx context.Context, count int) error
- loadHistory · method · L174-L201 — func (b *contextBuilder) loadHistory(ctx context.Context) error
- messageGroups · function · L205-L227 — func messageGroups(messages []llm.Message) [][]llm.Message
- snapshotSummaryMessages · function · L229-L231 — func snapshotSummaryMessages(summary string, tail []llm.Message) []llm.Message
- compactSnapshot · method · L233-L272 — func (b *contextBuilder) compactSnapshot(ctx context.Context, base []llm.Message, keepTokens int, key string) ([]llm.Message, error)
- prepare · method · L274-L338 — func (b *contextBuilder) prepare(ctx context.Context, snapshot Snapshot, question string, options ContextOptions, force bool) (llm.CompletionRequest, error)
- isContextOverflow · function · L340-L351 — func isContextOverflow(err error) bool
- Respond · method · L355-L394 — func (s SideQuestionService) Respond(ctx context.Context, snapshot Snapshot, question string, replay Replay, options ContextOptions, update func(Answer, ContextInfo)) (out Answer, info ContextInfo, err error)
