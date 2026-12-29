# notify/wecom.go

- weComChannel · struct · L23-L23 — weComChannel
- Kind · method · L25-L25 — func (weComChannel) Kind() string
- DefaultRatePerMin · method · L27-L27 — func (weComChannel) DefaultRatePerMin() int
- SecretKeys · method · L31-L31 — func (weComChannel) SecretKeys() []string
- DestinationKeys · method · L34-L34 — func (weComChannel) DestinationKeys() []string
- Validate · method · L36-L45 — func (weComChannel) Validate(cfg map[string]any) error
- Send · method · L47-L81 — func (c weComChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
