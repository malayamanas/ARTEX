# notify/dingtalk.go

- dingTalkChannel · struct · L29-L29 — dingTalkChannel
- Kind · method · L31-L31 — func (dingTalkChannel) Kind() string
- DefaultRatePerMin · method · L33-L33 — func (dingTalkChannel) DefaultRatePerMin() int
- SecretKeys · method · L37-L37 — func (dingTalkChannel) SecretKeys() []string
- DestinationKeys · method · L41-L41 — func (dingTalkChannel) DestinationKeys() []string
- Validate · method · L43-L52 — func (dingTalkChannel) Validate(cfg map[string]any) error
- Send · method · L56-L114 — func (c dingTalkChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
- dingTalkSignedURL · function · L123-L142 — func dingTalkSignedURL(hook, secret string, now time.Time) (string, error)
- validateHTTPURL · function · L165-L188 — func validateHTTPURL(raw string) error
