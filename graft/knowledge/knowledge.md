# knowledge/knowledge.go

- Entry · struct · L22-L30 — Entry
- SourceInfo · struct · L34-L42 — SourceInfo
- source · struct · L44-L48 — source
- Pack · struct · L51-L54 — Pack
- Default · function · L66-L69 — func Default() (*Pack, error)
- Load · function · L73-L126 — func Load() (*Pack, error)
- SourceNames · method · L129-L136 — func (p *Pack) SourceNames() []string
- SourceInfo · method · L139-L148 — func (p *Pack) SourceInfo(name string) (SourceInfo, bool)
- CanonicalCWE · function · L153-L171 — func CanonicalCWE(value string) string
- Search · method · L175-L242 — func (p *Pack) Search(source, query string, limit int) ([]Entry, int, error)
- hit · struct · L194-L197 — hit
- containsAll · function · L244-L251 — func containsAll(hay string, tokens []string) bool
