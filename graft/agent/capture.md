# agent/capture.go

- captureRun · function · L30-L34 — func captureRun(ctx context.Context, opts agentcore.Options, input string, emit func(db.Activity)) (string, harness.TerminalReason, error)
- toolActivityMeta · struct · L38-L44 — toolActivityMeta
- raw · method · L46-L52 — func (m toolActivityMeta) raw() json.RawMessage
- captureRunSession · function · L57-L253 — func captureRunSession(ctx context.Context, s *agentcore.Session, input string, emit func(db.Activity)) (string, harness.TerminalReason, error)
- toolCall · struct · L89-L89 — toolCall
- activityWithUsage · function · L255-L265 — func activityWithUsage(activity db.Activity, usage *llm.Usage) db.Activity
- blocksText · function · L268-L279 — func blocksText(blocks []llm.ContentBlock) string
- firstLine · function · L282-L291 — func firstLine(s string, max int) string
- approvalHistory · function · L296-L315 — func approvalHistory(messages []llm.Message) []db.InterceptContextEntry
