# agent/webfetch_redirect_test.go

- passHooks · struct · L28-L28 — passHooks
- PreToolUse · method · L30-L32 — func (passHooks) PreToolUse(context.Context, string, []byte) (bool, string, []byte)
- PostToolUse · method · L34-L34 — func (passHooks) PostToolUse(context.Context, string, []byte, []byte, bool)
- Stop · method · L36-L38 — func (passHooks) Stop(context.Context, []llm.Message) (bool, []string, string)
- redirectPair · struct · L42-L46 — redirectPair
- newRedirectPair · function · L48-L65 — func newRedirectPair(t *testing.T) redirectPair
- gatedScope · function · L69-L74 — func gatedScope(t *testing.T, d *db.DB, taskID string) intercept.TargetScope
- openRedirectRequests · function · L77-L93 — func openRedirectRequests(t *testing.T, d *db.DB, taskID string) []string
- fetchInputJSON · function · L95-L98 — func fetchInputJSON(u string) string
- TestWebFetchRedirectCheckWiredOnEveryAgentKind · function · L107-L161 — func TestWebFetchRedirectCheckWiredOnEveryAgentKind(t *testing.T)
- TestWebFetchGatedScopeHasNoDirectRetry · function · L166-L191 — func TestWebFetchGatedScopeHasNoDirectRetry(t *testing.T)
- TestWebFetchRedirectGateOffUnchanged · function · L196-L229 — func TestWebFetchRedirectGateOffUnchanged(t *testing.T)
- pinTarget · function · L233-L252 — func pinTarget(t *testing.T, d *db.DB, scope intercept.TargetScope, rawURL string)
- callWebFetch · function · L255-L266 — func callWebFetch(t *testing.T, ctx context.Context, proxy, u string) (string, bool)
