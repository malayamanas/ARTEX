# landlock/policy.go

- Access · type · L37-L37 — Access uint8
- String · method · L49-L64 — func (a Access) String() string
- Valid · method · L67-L69 — func (a Access) Valid() bool
- Rule · struct · L73-L79 — Rule
- Policy · struct · L82-L84 — Policy
- Validate · method · L88-L107 — func (p Policy) Validate() error
- ManifestEntry · struct · L112-L116 — ManifestEntry
- Manifest · method · L121-L142 — func (p Policy) Manifest() []ManifestEntry
- Effective · method · L145-L153 — func (p Policy) Effective(path string) Access
- Paths · method · L157-L169 — func (p Policy) Paths(want Access) []string
