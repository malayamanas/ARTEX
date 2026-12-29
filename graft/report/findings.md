# report/findings.go

- sortFindingsForExport · function · L26-L34 — func sortFindingsForExport(fs []*db.DBFinding)
- findingTitle · function · L37-L39 — func findingTitle(f *db.DBFinding) string
- FindingsMarkdown · function · L42-L71 — func FindingsMarkdown(fs []*db.DBFinding, generatedAt time.Time) string
- SingleFindingMarkdown · function · L74-L79 — func SingleFindingMarkdown(f *db.DBFinding, generatedAt time.Time) string
- writeExportDetails · function · L83-L121 — func writeExportDetails(b *strings.Builder, f *db.DBFinding, generatedAt *time.Time)
- stripCombiningAndFormat · function · L130-L138 — func stripCombiningAndFormat(s string) string
- truncateUTF8Bytes · function · L140-L162 — func truncateUTF8Bytes(s string, maxBytes int) string
- FindingFilename · function · L167-L196 — func FindingFilename(f *db.DBFinding) string
- writeCVSSLine · function · L202-L212 — func writeCVSSLine(b *strings.Builder, vector, severity string)
- FindingsCSV · function · L216-L251 — func FindingsCSV(fs []*db.DBFinding) []byte
- csvCell · function · L256-L265 — func csvCell(s string) string
- findingTrafficIDs · function · L267-L273 — func findingTrafficIDs(f *db.DBFinding) string
- findingTrafficMarkdown · function · L275-L297 — func findingTrafficMarkdown(f *db.DBFinding, attachments bool) string
- fencedBlock · function · L303-L317 — func fencedBlock(s string) string
