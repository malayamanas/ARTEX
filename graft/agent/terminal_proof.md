# agent/terminal_proof.go

- terminalProof · struct · L20-L26 — terminalProof
- endOnTerminalProof · function · L30-L47 — func endOnTerminalProof(opts *agentcore.Options, met func() bool) *terminalProof
- check · method · L52-L61 — func (p *terminalProof) check(msgs []llm.Message) bool
- endsWithProof · function · L67-L91 — func endsWithProof(msgs []llm.Message) bool
- describe · method · L95-L101 — func (p *terminalProof) describe(r db.Activity, tsx *ToolSet) db.Activity
- observe · method · L103-L107 — func (p *terminalProof) observe(stop string)
- Complete · method · L109-L120 — func (p *terminalProof) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L122-L141 — func (p *terminalProof) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- proofCompactor · struct · L144-L147 — proofCompactor
- Pre · method · L149-L154 — func (c *proofCompactor) Pre(ctx context.Context, msgs []llm.Message, lastInputTokens int) []llm.Message
- proofContextCompactor · struct · L157-L160 — proofContextCompactor
