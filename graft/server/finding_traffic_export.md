# server/finding_traffic_export.go

- writeFindingsEvidenceZip · function · L18-L25 — func writeFindingsEvidenceZip(out io.Writer, findings []*db.DBFinding, stage string, now time.Time) error
- writeFindingsZipEntries · function · L27-L90 — func writeFindingsZipEntries(zw *zip.Writer, findings []*db.DBFinding, stage string, now time.Time) error
- buildFindingsEvidenceZip · function · L92-L121 — func buildFindingsEvidenceZip(path string, findings []*db.DBFinding, stage string, now time.Time) error
