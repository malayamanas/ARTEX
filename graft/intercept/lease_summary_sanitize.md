# intercept/lease_summary_sanitize.go

- isLeaseSummaryInvisible · function · L53-L64 — func isLeaseSummaryInvisible(r rune) bool
- foldLeaseSummaryConfusable · function · L66-L207 — func foldLeaseSummaryConfusable(r rune) (byte, bool)
- isLeaseSummaryASCIIWordChar · function · L209-L211 — func isLeaseSummaryASCIIWordChar(b byte) bool
- isNextLeaseSummaryWordChar · function · L213-L230 — func isNextLeaseSummaryWordChar(s string, idx int) bool
- canonicalizeLeaseSummary · function · L235-L281 — func canonicalizeLeaseSummary(s string) string
- SanitizeLeaseSummary · function · L286-L300 — func SanitizeLeaseSummary(summary string) string
