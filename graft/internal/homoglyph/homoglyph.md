# internal/homoglyph/homoglyph.go

- Script · type · L34-L34 — Script string
- Finding · struct · L48-L64 — Finding
- Result · struct · L67-L69 — Result
- Suspicious · method · L72-L72 — func (r Result) Suspicious() bool
- Detect · function · L77-L116 — func Detect(text string) Result
- IsSuspicious · function · L120-L122 — func IsSuspicious(text string) bool
- analyzeToken · function · L129-L165 — func analyzeToken(token string, letters []letter, res *Result)
- letter · struct · L168-L172 — letter
- newFinding · function · L177-L190 — func newFinding(token string, l letter, reason string, dominant Script) Finding
- isCompatibilityLetter · function · L195-L200 — func isCompatibilityLetter(r rune) bool
- scriptOf · function · L207-L222 — func scriptOf(r rune) Script
- skeletonOf · function · L248-L257 — func skeletonOf(r rune) (rune, bool)
