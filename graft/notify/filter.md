# notify/filter.go

- Filter · struct · L14-L33 — Filter
- ParseFilter · function · L43-L51 — func ParseFilter(raw []byte) Filter
- ValidMinSeverity · function · L55-L61 — func ValidMinSeverity(s string) bool
- Validate · method · L78-L93 — func (f Filter) Validate() error
- Match · function · L101-L127 — func Match(f Filter, s Snapshot) bool
- intersectsInt · function · L129-L138 — func intersectsInt(a, b []int64) bool
- containsAnyFold · function · L142-L151 — func containsAnyFold(s string, keywords []string) bool
