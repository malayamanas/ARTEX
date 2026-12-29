# db/company_scope.go

- ParsedScope · struct · L17-L23 — ParsedScope
- ScopeInput · struct · L27-L30 — ScopeInput
- NormalizeICP · function · L34-L41 — func NormalizeICP(value string) string
- normalizeKeyword · function · L43-L45 — func normalizeKeyword(value string) string
- looksLikeIPAddress · function · L47-L88 — func looksLikeIPAddress(value string) bool
- ParseScopeInput · function · L92-L123 — func ParseScopeInput(input ScopeInput) (ParsedScope, error)
- ParseAutoScopeLine · function · L128-L167 — func ParseAutoScopeLine(line string) (ParsedScope, error)
- scopeHostname · function · L169-L220 — func scopeHostname(raw string) (host string, wildcard bool, err error)
- ParseScopeLine · function · L225-L303 — func ParseScopeLine(line string) (ParsedScope, error)
