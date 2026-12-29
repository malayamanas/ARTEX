# chatbridge/bridge.go

- Update · struct · L26-L56 — Update
- Button · struct · L60-L63 — Button
- Identity · struct · L70-L74 — Identity
- Transport · interface · L77-L109 — Transport
- TextLimitProvider · interface · L117-L119 — TextLimitProvider
- TextLimit · function · L123-L130 — func TextLimit(t Transport) int
- Get · function · L137-L140 — func Get(kind string) (Transport, bool)
- Kinds · function · L143-L150 — func Kinds() []string
- NormalizeAllowedChats · function · L161-L163 — func NormalizeAllowedChats(t Transport, ids []string) ([]string, error)
- NormalizeAllowedUsers · function · L166-L168 — func NormalizeAllowedUsers(t Transport, ids []string) ([]string, error)
- normalizeIDs · function · L170-L188 — func normalizeIDs(ids []string, what string, validate func(string) error, max int) ([]string, error)
