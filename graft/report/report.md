# report/report.go

- Input · struct · L16-L38 — Input
- findingView · struct · L43-L52 — findingView
- parseFinding · function · L54-L68 — func parseFinding(n *db.Node) findingView
- severityRank · function · L75-L83 — func severityRank(s string) int
- findingCounts · struct · L87-L90 — findingCounts
- add · method · L92-L107 — func (c *findingCounts) add(severity string, q Quality)
- writeSummary · method · L109-L126 — func (c *findingCounts) writeSummary(b *strings.Builder)
- findingHeading · function · L128-L130 — func findingHeading(severity, name string) string
- severityLabel · function · L135-L137 — func severityLabel(severity string) string
- headingName · function · L147-L157 — func headingName(name string) string
- writeFindingSummary · function · L164-L183 — func writeFindingSummary(b *strings.Builder, name, summary string, single bool)
- escapeHeadingMarkers · function · L188-L201 — func escapeHeadingMarkers(s string) string
- reportTime · function · L203-L208 — func reportTime(t time.Time) string
- Markdown · function · L211-L315 — func Markdown(in Input) string
- writeResidual · function · L319-L352 — func writeResidual(b *strings.Builder, r *db.CoverageResidual)
- nz · function · L354-L359 — func nz(s, d string) string
