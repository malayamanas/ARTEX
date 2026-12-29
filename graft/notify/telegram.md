# notify/telegram.go

- telegramChannel · struct · L25-L25 — telegramChannel
- Kind · method · L27-L27 — func (telegramChannel) Kind() string
- DefaultRatePerMin · method · L31-L31 — func (telegramChannel) DefaultRatePerMin() int
- SecretKeys · method · L35-L35 — func (telegramChannel) SecretKeys() []string
- DestinationKeys · method · L39-L39 — func (telegramChannel) DestinationKeys() []string
- Validate · method · L41-L54 — func (telegramChannel) Validate(cfg map[string]any) error
- Send · method · L56-L93 — func (c telegramChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
- telegramEndpoint · function · L98-L113 — func telegramEndpoint(cfg map[string]any) (string, error)
- telegramHTML · function · L117-L157 — func telegramHTML(m Message) (string, int)
- telegramFit · function · L161-L174 — func telegramFit(body, footer string) string
- telegramFooter · function · L182-L191 — func telegramFooter(url, label string) string
- telegramEscape · function · L197-L202 — func telegramEscape(s string) string
- telegramEscapeAttr · function · L207-L211 — func telegramEscapeAttr(s string) string
