# notify/line.go

- lineChannel · struct · L40-L40 — lineChannel
- Kind · method · L42-L42 — func (lineChannel) Kind() string
- DefaultRatePerMin · method · L46-L46 — func (lineChannel) DefaultRatePerMin() int
- SecretKeys · method · L50-L50 — func (lineChannel) SecretKeys() []string
- DestinationKeys · method · L56-L56 — func (lineChannel) DestinationKeys() []string
- Validate · method · L58-L77 — func (lineChannel) Validate(cfg map[string]any) error
- lineCheckBaseURL · function · L101-L129 — func lineCheckBaseURL(base string) error
- isLoopbackHost · function · L132-L140 — func isLoopbackHost(host string) bool
- Send · method · L142-L174 — func (c lineChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
- lineEndpoint · function · L179-L199 — func lineEndpoint(cfg map[string]any) (string, error)
- lineText · function · L204-L255 — func lineText(m Message) (string, int)
- lineFit · function · L271-L278 — func lineFit(body string, keep int, tail string) string
- truncateUTF16 · function · L283-L299 — func truncateUTF16(s string, max int) string
