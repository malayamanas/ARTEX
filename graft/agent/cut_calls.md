# agent/cut_calls.go

- cutCall · struct · L31-L35 — cutCall
- markCutCall · function · L40-L51 — func markCutCall(raw []byte, cause string) []byte
- cutCallOf · function · L54-L64 — func cutCallOf(input []byte) *cutCall
- cutCallProvider · struct · L66-L66 — cutCallProvider
- Stream · method · L72-L133 — func (p cutCallProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L135-L163 — func (p cutCallProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- cutCallHooks · struct · L167-L167 — cutCallHooks
- PreToolUse · method · L169-L183 — func (h cutCallHooks) PreToolUse(ctx context.Context, name string, input []byte) (bool, string, []byte)
- PostToolUse · method · L185-L189 — func (h cutCallHooks) PostToolUse(ctx context.Context, name string, input, result []byte, isErr bool)
- Stop · method · L191-L196 — func (h cutCallHooks) Stop(ctx context.Context, messages []llm.Message) (bool, []string, string)
