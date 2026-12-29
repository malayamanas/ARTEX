# chatbridge/telegram_test.go

- fakeTelegram · struct · L21-L26 — fakeTelegram
- newFakeTelegram · function · L28-L55 — func newFakeTelegram(t *testing.T) (*fakeTelegram, map[string]any)
- handle · method · L57-L61 — func (f *fakeTelegram) handle(method string, answer func(http.ResponseWriter))
- on · method · L63-L68 — func (f *fakeTelegram) on(method, body string, status int)
- body · method · L71-L80 — func (f *fakeTelegram) body(t *testing.T, method string) map[string]any
- TestTelegramValidate · function · L82-L101 — func TestTelegramValidate(t *testing.T)
- TestTelegramValidateRequiresHTTPS · function · L103-L114 — func TestTelegramValidateRequiresHTTPS(t *testing.T)
- TestTruncateUTF16 · function · L116-L140 — func TestTruncateUTF16(t *testing.T)
- TestTelegramPollParsesAndSendsOffset · function · L142-L172 — func TestTelegramPollParsesAndSendsOffset(t *testing.T)
- TestTelegramSendIsPlainTextAndTruncated · function · L174-L203 — func TestTelegramSendIsPlainTextAndTruncated(t *testing.T)
- TestTelegramIdentity · function · L205-L212 — func TestTelegramIdentity(t *testing.T)
- TestTelegramErrorsNeverCarryTheToken · function · L214-L246 — func TestTelegramErrorsNeverCarryTheToken(t *testing.T)
- TestTelegramPollHonoursCancel · function · L248-L271 — func TestTelegramPollHonoursCancel(t *testing.T)
- TestConfigMaskAndPrepare · function · L273-L296 — func TestConfigMaskAndPrepare(t *testing.T)
- TestTelegramValidateUserID · function · L298-L310 — func TestTelegramValidateUserID(t *testing.T)
- TestTelegramButtonsEditAndCallbacks · function · L312-L373 — func TestTelegramButtonsEditAndCallbacks(t *testing.T)
- TestPrepareConfigUpdateBlankDestinationUnchanged · function · L375-L405 — func TestPrepareConfigUpdateBlankDestinationUnchanged(t *testing.T)
