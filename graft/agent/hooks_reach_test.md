# agent/hooks_reach_test.go

- recordingHooks · struct · L25-L28 — recordingHooks
- recordedHookCall · struct · L30-L34 — recordedHookCall
- PreToolUse · method · L36-L42 — func (h *recordingHooks) PreToolUse(ctx context.Context, name string, _ []byte) (bool, string, []byte)
- PostToolUse · method · L44-L44 — func (h *recordingHooks) PostToolUse(context.Context, string, []byte, []byte, bool)
- Stop · method · L46-L48 — func (h *recordingHooks) Stop(context.Context, []llm.Message) (bool, []string, string)
- assertOneScopedCall · method · L52-L69 — func (h *recordingHooks) assertOneScopedCall(t *testing.T, tool, taskID string)
- toolCallThenStop · function · L73-L90 — func toolCallThenStop(tool, input string) captureUsageProvider
- hookReachFixture · struct · L94-L102 — hookReachFixture
- newHookReachFixture · function · L104-L120 — func newHookReachFixture(t *testing.T) hookReachFixture
- assertToolDidNotRun · method · L122-L127 — func (f hookReachFixture) assertToolDidNotRun(t *testing.T)
- TestPlannerToolCallReachesHooks · function · L129-L138 — func TestPlannerToolCallReachesHooks(t *testing.T)
- TestMainAgentToolCallReachesHooks · function · L140-L153 — func TestMainAgentToolCallReachesHooks(t *testing.T)
- TestWorkerToolCallReachesHooks · function · L155-L170 — func TestWorkerToolCallReachesHooks(t *testing.T)
- TestChatToolCallReachesHooks · function · L175-L186 — func TestChatToolCallReachesHooks(t *testing.T)
