# agent/dreamer_repair_test.go

- scriptedDreamer · function · L15-L26 — func scriptedDreamer(t *testing.T, requests *[]llm.CompletionRequest, answers ...string) Dreamer
- TestDreamerRepairsARefusedAnswerWithTheExactError · function · L28-L51 — func TestDreamerRepairsARefusedAnswerWithTheExactError(t *testing.T)
- TestDreamerRepairKeepsConfiguredMaxTokens · function · L53-L69 — func TestDreamerRepairKeepsConfiguredMaxTokens(t *testing.T)
- TestDreamerDoesNotRepairOversizedAnswer · function · L71-L81 — func TestDreamerDoesNotRepairOversizedAnswer(t *testing.T)
- TestDreamerRepairIsBoundedAndReturnsTheLastError · function · L83-L98 — func TestDreamerRepairIsBoundedAndReturnsTheLastError(t *testing.T)
- TestDreamerRepairOfAnEmptyAnswerSendsNoEmptyMessage · function · L100-L109 — func TestDreamerRepairOfAnEmptyAnswerSendsNoEmptyMessage(t *testing.T)
- TestDreamerRepairOfBrokenUTF8SendsValidText · function · L111-L119 — func TestDreamerRepairOfBrokenUTF8SendsValidText(t *testing.T)
- TestDreamerDoesNotRepairProviderErrorsToolCallsOrCutAnswers · function · L121-L150 — func TestDreamerDoesNotRepairProviderErrorsToolCallsOrCutAnswers(t *testing.T)
- TestDreamerRepairStopsWhenTheTaskIsCanceled · function · L152-L165 — func TestDreamerRepairStopsWhenTheTaskIsCanceled(t *testing.T)
- TestDreamerErrorsNameTheItem · function · L167-L189 — func TestDreamerErrorsNameTheItem(t *testing.T)
