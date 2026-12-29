# notify/feishu.go

- feishuChannel · struct · L25-L25 — feishuChannel
- Kind · method · L27-L27 — func (feishuChannel) Kind() string
- DefaultRatePerMin · method · L30-L30 — func (feishuChannel) DefaultRatePerMin() int
- SecretKeys · method · L34-L34 — func (feishuChannel) SecretKeys() []string
- DestinationKeys · method · L38-L38 — func (feishuChannel) DestinationKeys() []string
- Validate · method · L40-L49 — func (feishuChannel) Validate(cfg map[string]any) error
- Send · method · L51-L92 — func (c feishuChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
- feishuSign · function · L105-L109 — func feishuSign(timestamp, secret string) string
- feishuSeverityTemplate · function · L113-L126 — func feishuSeverityTemplate(severity string) string
- feishuCard · function · L142-L204 — func feishuCard(m Message) (map[string]any, int)
- feishuJSONSize · function · L207-L210 — func feishuJSONSize(v any) int
- feishuMarkdownDiv · function · L212-L214 — func feishuMarkdownDiv(content string) map[string]any
- feishuButton · function · L216-L226 — func feishuButton(label, url string) map[string]any
- feishuItemLines · function · L234-L252 — func feishuItemLines(it Item, lim Limits) string
- feishuBatchLine · function · L255-L261 — func feishuBatchLine(it Item, index int, lim Limits) string
