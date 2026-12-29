# agent/grep.go

- confinedGrepLimits · struct · L30-L35 — confinedGrepLimits
- grepInput · struct · L44-L58 — grepInput
- grepSearch · struct · L62-L75 — grepSearch
- runConfinedGrep · function · L77-L79 — func runConfinedGrep(w *workRoot, input json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
- runConfinedGrepWithLimits · function · L81-L135 — func runConfinedGrepWithLimits(w *workRoot, input json.RawMessage, tc *actool.ToolContext, limits confinedGrepLimits) (actool.Result, error)
- prepare · method · L137-L216 — func (s *grepSearch) prepare() error
- grepRegexCost · function · L221-L233 — func grepRegexCost(expr *syntax.Regexp) int64
- grepPaddedLiteral · function · L238-L267 — func grepPaddedLiteral(expr *syntax.Regexp) func([]byte) bool
- entries · method · L271-L304 — func (s *grepSearch) entries(rel string) []string
- walk · method · L307-L362 — func (s *grepSearch) walk(base, rel string, depth int) bool
- scan · method · L364-L415 — func (s *grepSearch) scan(rel, shown string, size int64) bool
- matchData · method · L419-L555 — func (s *grepSearch) matchData(data []byte, more *io.LimitedReader, shown string, remainingWork int64) (int, error)
