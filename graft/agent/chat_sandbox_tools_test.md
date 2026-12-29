# agent/chat_sandbox_tools_test.go

- requestProbe · struct · L16-L20 — requestProbe
- Stream · method · L22-L35 — func (p *requestProbe) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L37-L46 — func (p *requestProbe) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestChatWithholdsSandboxToolsWithoutSandboxContext · function · L48-L88 — func TestChatWithholdsSandboxToolsWithoutSandboxContext(t *testing.T)
