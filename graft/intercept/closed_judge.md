# intercept/closed_judge.go

- ReviewPolicy · struct · L63-L66 — ReviewPolicy
- buildClosedJudgePrompt · function · L79-L107 — func buildClosedJudgePrompt() string
- operatorPolicy · function · L111-L120 — func operatorPolicy(prompt string) *ReviewPolicy
- judgeClosed · function · L126-L150 — func judgeClosed(ctx context.Context, cp Completer, profileID int64, policy, tool string, arguments json.RawMessage) (Decision, []byte)
- decideClosed · function · L162-L192 — func decideClosed(answers []db.JudgeAnswer) (action, reason string)
- closedTrigger · function · L194-L200 — func closedTrigger(action string, a db.JudgeAnswer) string
- parseClosedAnswers · function · L206-L241 — func parseClosedAnswers(text string) ([]db.JudgeAnswer, error)
- strictObject · function · L245-L273 — func strictObject(data []byte) (map[string]json.RawMessage, error)
