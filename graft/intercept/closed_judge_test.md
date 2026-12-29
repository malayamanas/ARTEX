# intercept/closed_judge_test.go

- closedReply · function · L15-L26 — func closedReply(set map[string]string) string
- fakeCompleter · struct · L29-L34 — fakeCompleter
- complete · method · L36-L40 — func (f *fakeCompleter) complete(_ context.Context, profileID int64, system, user string) (string, int64, error)
- closedCfg · function · L42-L45 — func closedCfg() JudgeConfig
- TestClosedJudgeDecisionTable · function · L51-L116 — func TestClosedJudgeDecisionTable(t *testing.T)
- TestClosedJudgeArgumentCapBoundary · function · L119-L133 — func TestClosedJudgeArgumentCapBoundary(t *testing.T)
- TestClosedJudgeAuditRecordsAnswers · function · L137-L149 — func TestClosedJudgeAuditRecordsAnswers(t *testing.T)
- TestClosedJudgeIsTheDefaultMode · function · L153-L164 — func TestClosedJudgeIsTheDefaultMode(t *testing.T)
- TestClosedJudgePromptGolden · function · L168-L178 — func TestClosedJudgePromptGolden(t *testing.T)
- TestFreeformJudgeUnchanged · function · L185-L226 — func TestFreeformJudgeUnchanged(t *testing.T)
- TestOperatorPolicyIsBoundedData · function · L231-L251 — func TestOperatorPolicyIsBoundedData(t *testing.T)
- TestDefaultJudgeFailActionIsAsk · function · L253-L257 — func TestDefaultJudgeFailActionIsAsk(t *testing.T)
