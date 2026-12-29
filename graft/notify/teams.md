# notify/teams.go

- teamsChannel · struct · L31-L31 — teamsChannel
- Kind · method · L58-L58 — func (teamsChannel) Kind() string
- DefaultRatePerMin · method · L60-L60 — func (teamsChannel) DefaultRatePerMin() int
- SecretKeys · method · L63-L63 — func (teamsChannel) SecretKeys() []string
- DestinationKeys · method · L65-L65 — func (teamsChannel) DestinationKeys() []string
- teamsHostAllowed · function · L67-L79 — func teamsHostAllowed(host string) bool
- teamsLegacyHost · function · L81-L88 — func teamsLegacyHost(host string) bool
- Validate · method · L92-L143 — func (teamsChannel) Validate(cfg map[string]any) error
- Send · method · L145-L159 — func (c teamsChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
- teamsCard · function · L177-L241 — func teamsCard(m Message) (map[string]any, int)
- teamsShrink · function · L248-L265 — func teamsShrink(card map[string]any, values []map[string]any)
- teamsPayload · function · L268-L277 — func teamsPayload(card map[string]any) map[string]any
- teamsBuild · function · L279-L290 — func teamsBuild(body, actions []any) map[string]any
- teamsTitle · function · L294-L296 — func teamsTitle(text string) map[string]any
- teamsPlainRun · function · L299-L301 — func teamsPlainRun(text string) map[string]any
- teamsBlock · function · L303-L309 — func teamsBlock(runs ...map[string]any) map[string]any
- teamsOpenURL · function · L311-L313 — func teamsOpenURL(title, u string) map[string]any
- teamsJSONSize · function · L317-L323 — func teamsJSONSize(v any) int
