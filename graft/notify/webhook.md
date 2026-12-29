# notify/webhook.go

- webhookChannel · struct · L20-L20 — webhookChannel
- Kind · method · L22-L22 — func (webhookChannel) Kind() string
- DefaultRatePerMin · method · L26-L26 — func (webhookChannel) DefaultRatePerMin() int
- SecretKeys · method · L34-L34 — func (webhookChannel) SecretKeys() []string
- DestinationKeys · method · L39-L39 — func (webhookChannel) DestinationKeys() []string
- webhookTemplateData · struct · L65-L74 — webhookTemplateData
- webhookItem · struct · L76-L90 — webhookItem
- Validate · method · L92-L109 — func (webhookChannel) Validate(cfg map[string]any) error
- Send · method · L111-L154 — func (c webhookChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
- renderWebhookBody · function · L158-L171 — func renderWebhookBody(tpl string, m Message) (string, error)
- parseWebhookTemplate · function · L179-L181 — func parseWebhookTemplate(tpl string) (*template.Template, error)
- newWebhookTemplateData · function · L215-L243 — func newWebhookTemplateData(m Message) webhookTemplateData
