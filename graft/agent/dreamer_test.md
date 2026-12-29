# agent/dreamer_test.go

- dreamerProvider · struct · L14-L17 — dreamerProvider
- Complete · method · L19-L21 — func (p dreamerProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- dreamerMessage · function · L23-L25 — func dreamerMessage(text string) llm.Message
- dreamerSnapshot · function · L27-L33 — func dreamerSnapshot() DreamerSnapshot
- TestDreamerPromptRejectsMetaAuditAndBoundsAdvice · function · L41-L53 — func TestDreamerPromptRejectsMetaAuditAndBoundsAdvice(t *testing.T)
- TestDreamerReturnsReviewWithoutToolsOrMutatingSources · function · L55-L92 — func TestDreamerReturnsReviewWithoutToolsOrMutatingSources(t *testing.T)
- TestDreamerMaxTokensOption · function · L94-L118 — func TestDreamerMaxTokensOption(t *testing.T)
- TestDreamerCompletedTaskRuns · function · L120-L132 — func TestDreamerCompletedTaskRuns(t *testing.T)
- TestDreamerDisabledAndInactiveMakeNoCall · function · L134-L163 — func TestDreamerDisabledAndInactiveMakeNoCall(t *testing.T)
- TestDreamerRejectsInvalidSourceWindowBeforeCallingProvider · function · L165-L205 — func TestDreamerRejectsInvalidSourceWindowBeforeCallingProvider(t *testing.T)
- TestDreamerAdviceValidationBoundaries · function · L207-L251 — func TestDreamerAdviceValidationBoundaries(t *testing.T)
- TestDreamerRejectsUnusableCompletion · function · L253-L300 — func TestDreamerRejectsUnusableCompletion(t *testing.T)
- TestDreamerCanceledBeforeCallAndMissingProvider · function · L302-L313 — func TestDreamerCanceledBeforeCallAndMissingProvider(t *testing.T)
- TestDreamerSourceInstructionsStayInsideDataBoundary · function · L315-L333 — func TestDreamerSourceInstructionsStayInsideDataBoundary(t *testing.T)
- TestDreamerCancellationDiscardsLateSuccess · function · L335-L356 — func TestDreamerCancellationDiscardsLateSuccess(t *testing.T)
- TestDreamerRejectsToolBlockEvenWithNormalStop · function · L358-L367 — func TestDreamerRejectsToolBlockEvenWithNormalStop(t *testing.T)
- TestDreamerEmptyReviewAndProviderFailure · function · L369-L383 — func TestDreamerEmptyReviewAndProviderFailure(t *testing.T)
