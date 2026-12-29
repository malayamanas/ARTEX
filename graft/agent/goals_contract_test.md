# agent/goals_contract_test.go

- scriptedDecomposerProvider · struct · L19-L23 — scriptedDecomposerProvider
- Stream · method · L25-L43 — func (p *scriptedDecomposerProvider) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L45-L54 — func (p *scriptedDecomposerProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- calls · method · L56-L60 — func (p *scriptedDecomposerProvider) calls() int
- plainTextTurn · function · L62-L67 — func plainTextTurn(text string) []llm.StreamEvent
- toolCallTurn · function · L69-L75 — func toolCallTurn(id, name, inputJSON string) []llm.StreamEvent
- TestDecomposeGoalsPlainTextToolCallFailsAfterSingleRetry · function · L77-L117 — func TestDecomposeGoalsPlainTextToolCallFailsAfterSingleRetry(t *testing.T)
- TestDecomposeGoalsSingleRetrySucceeds · function · L119-L147 — func TestDecomposeGoalsSingleRetrySucceeds(t *testing.T)
- TestDecomposeGoalsValidStructuredToolCallAccepted · function · L149-L176 — func TestDecomposeGoalsValidStructuredToolCallAccepted(t *testing.T)
- TestDecomposeGoalsRejectsEmptyTaskGoalAndEmptyToolArgs · function · L178-L206 — func TestDecomposeGoalsRejectsEmptyTaskGoalAndEmptyToolArgs(t *testing.T)
- TestPlannerRefusesEmptyContextAndOverviewOmitsEmptyFields · function · L208-L277 — func TestPlannerRefusesEmptyContextAndOverviewOmitsEmptyFields(t *testing.T)
- TestDecomposeGoalsNoProviderReturnsSentinel · function · L278-L290 — func TestDecomposeGoalsNoProviderReturnsSentinel(t *testing.T)
