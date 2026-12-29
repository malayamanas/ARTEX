# agent/grep_filter.go

- globPattern · struct · L18-L22 — globPattern
- compileGlob · function · L24-L68 — func compileGlob(pattern string) (*globPattern, error)
- splitGlobPath · function · L71-L102 — func splitGlobPath(pat string) []string
- match · method · L107-L132 — func (g *globPattern) match(p string) (matched, tooLong bool)
- expandGlobBraces · function · L136-L190 — func expandGlobBraces(pattern string) ([]string, bool)
- grepFilter · struct · L194-L199 — grepFilter
- init · method · L201-L220 — func (f *grepFilter) init(pattern, typ string, budget int64) error
- match · method · L222-L238 — func (f *grepFilter) match(shown string) bool
