# sidequestion/request.go

- Exchange · struct · L13-L29 — Exchange
- Running · method · L31-L31 — func (e Exchange) Running() bool
- replayChars · function · L45-L51 — func replayChars(messages []llm.Message) int
- replayBlockChars · function · L53-L68 — func replayBlockChars(blocks []llm.ContentBlock) int
- EstimateInputTokens · function · L73-L83 — func EstimateInputTokens(req llm.CompletionRequest) int
- outputBudget · function · L85-L94 — func outputBudget(req llm.CompletionRequest, configured int) int
- inputBudget · function · L96-L102 — func inputBudget(s Snapshot, output int) int
- exchangeMessages · function · L104-L110 — func exchangeMessages(e Exchange) []llm.Message
- assemble · function · L112-L122 — func assemble(req llm.CompletionRequest, base []llm.Message, summary string, history []Exchange, question string) llm.CompletionRequest
