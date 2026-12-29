# server/loop_handoff_test.go

- bashScriptProvider · struct · L22-L25 — bashScriptProvider
- Stream · method · L27-L44 — func (p *bashScriptProvider) Stream(context.Context, llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L46-L48 — func (p *bashScriptProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- sweepLoopCommands · function · L51-L57 — func sweepLoopCommands(target string) []string
- pollLoopCommands · function · L60-L63 — func pollLoopCommands(target string) []string
- runLoopingIntent · method · L69-L110 — func (f *targetScopeFixture) runLoopingIntent(t *testing.T, task *Task, commands func(target string) []string, loseClaim bool) (intentID int64, state string, asked bool)
- wakePlanner · function · L114-L127 — func wakePlanner(t *testing.T, f *targetScopeFixture, task *Task, intentID int64)
- TestPausedIntentKeepsTaskWithoutOpenGoalOpen · function · L132-L169 — func TestPausedIntentKeepsTaskWithoutOpenGoalOpen(t *testing.T)
- TestLoopHandoffAsksNothingAfterLostClaim · function · L173-L190 — func TestLoopHandoffAsksNothingAfterLostClaim(t *testing.T)
