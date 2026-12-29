# notify/slack.go

- slackChannel · struct · L26-L26 — slackChannel
- Kind · method · L45-L45 — func (slackChannel) Kind() string
- DefaultRatePerMin · method · L47-L47 — func (slackChannel) DefaultRatePerMin() int
- SecretKeys · method · L50-L50 — func (slackChannel) SecretKeys() []string
- DestinationKeys · method · L52-L52 — func (slackChannel) DestinationKeys() []string
- Validate · method · L56-L91 — func (slackChannel) Validate(cfg map[string]any) error
- Send · method · L93-L116 — func (c slackChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
- slackText · function · L128-L165 — func slackText(m Message) (string, int)
- slackFit · function · L172-L178 — func slackFit(body, tail string) string
- slackFooter · function · L183-L192 — func slackFooter(u, label string) string
- slackEscape · function · L198-L203 — func slackEscape(s string) string
- slackLink · function · L207-L212 — func slackLink(u, text string) string
