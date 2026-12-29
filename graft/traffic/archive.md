# traffic/archive.go

- ArchiveSnapshot · struct · L29-L33 — ArchiveSnapshot
- ArchiveExchange · struct · L35-L55 — ArchiveExchange
- ExportHosts · method · L60-L171 — func (t *Traffic) ExportHosts(hosts []string, dir string) (int64, error)
- splitLegacyArchiveHTTP · function · L174-L188 — func splitLegacyArchiveHTTP(raw []byte) (string, []byte)
- ImportArchive · method · L199-L323 — func (t *Traffic) ImportArchive(dir string) (int64, error)
- archiveBodyHeaders · function · L325-L351 — func archiveBodyHeaders(item ArchiveExchange) (http.Header, http.Header)
- parsedHeaderMap · function · L353-L359 — func parsedHeaderMap(headers []HARHeader) map[string]string
- archiveBody · method · L363-L386 — func (t *Traffic) archiveBody(body []byte, hash, contentType string, created map[string]struct{}) (storedBody, error)
- archiveIndex · method · L393-L419 — func (t *Traffic) archiveIndex(body storedBody, header http.Header) (string, error)
- archiveIndexBlob · function · L421-L439 — func archiveIndexBlob(blob io.ReadSeeker, header http.Header) (string, error)
- archiveIndexDecodes · function · L441-L455 — func archiveIndexDecodes(header http.Header) bool
- insertArchivedRewriteProvenance · function · L460-L474 — func insertArchivedRewriteProvenance(tx *sql.Tx, exchangeID string, ruleIDs []int64) error
- normalizeArchiveRuleIDs · function · L476-L491 — func normalizeArchiveRuleIDs(ids []int64) []int64
- uniqueArchiveHosts · function · L493-L509 — func uniqueArchiveHosts(hosts []string) []string
