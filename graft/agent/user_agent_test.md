# agent/user_agent_test.go

- serveUA · function · L13-L32 — func serveUA(t *testing.T, userAgent string) string
- TestUserAgentHeaderSetWhenConfigured · function · L34-L39 — func TestUserAgentHeaderSetWhenConfigured(t *testing.T)
- TestUserAgentHeaderDefaultWhenEmpty · function · L41-L47 — func TestUserAgentHeaderDefaultWhenEmpty(t *testing.T)
- TestValidateUserAgentRejectsNewline · function · L49-L53 — func TestValidateUserAgentRejectsNewline(t *testing.T)
- TestValidateUserAgentRejectsControlCharacters · function · L58-L69 — func TestValidateUserAgentRejectsControlCharacters(t *testing.T)
- TestValidateUserAgentAcceptsPrintableToken · function · L71-L76 — func TestValidateUserAgentAcceptsPrintableToken(t *testing.T)
- TestValidateUserAgentRejectsTooLong · function · L78-L82 — func TestValidateUserAgentRejectsTooLong(t *testing.T)
- TestValidateUserAgentTrimsAndAllowsEmpty · function · L84-L91 — func TestValidateUserAgentTrimsAndAllowsEmpty(t *testing.T)
