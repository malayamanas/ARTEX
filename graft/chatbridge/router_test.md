# chatbridge/router_test.go

- testRouter · function · L12-L21 — func testRouter() *Router
- msg · function · L23-L25 — func msg(chat, text string) Update
- TestRouteAllowedCommand · function · L27-L33 — func TestRouteAllowedCommand(t *testing.T)
- TestRouteCommandAddressedToThisOrOtherBot · function · L35-L43 — func TestRouteCommandAddressedToThisOrOtherBot(t *testing.T)
- TestRouteCommandArgsAfterNewlineOrTab · function · L45-L57 — func TestRouteCommandArgsAfterNewlineOrTab(t *testing.T)
- TestRouteUnknownChatRefusedOnceThenMuted · function · L59-L73 — func TestRouteUnknownChatRefusedOnceThenMuted(t *testing.T)
- TestRouteEmptyAllowlistRefusesEveryone · function · L75-L80 — func TestRouteEmptyAllowlistRefusesEveryone(t *testing.T)
- TestRouteRefusalMemoryIsBounded · function · L82-L98 — func TestRouteRefusalMemoryIsBounded(t *testing.T)
- TestRouterKeepRefusals · function · L100-L114 — func TestRouterKeepRefusals(t *testing.T)
- TestRouteDropsStaleAndBotAndEmpty · function · L116-L137 — func TestRouteDropsStaleAndBotAndEmpty(t *testing.T)
- TestRouteHelpAndUnknownAndPlainText · function · L139-L158 — func TestRouteHelpAndUnknownAndPlainText(t *testing.T)
- TestNormalizeAllowedChats · function · L160-L176 — func TestNormalizeAllowedChats(t *testing.T)
- itoa · function · L178-L187 — func itoa(i int) string
- TestRouteGroupServesOnlyAllowedUsers · function · L189-L231 — func TestRouteGroupServesOnlyAllowedUsers(t *testing.T)
- TestRouteCallbackAccess · function · L233-L274 — func TestRouteCallbackAccess(t *testing.T)
