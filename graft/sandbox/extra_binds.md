# sandbox/extra_binds.go

- extraBindPolicy · struct · L83-L87 — extraBindPolicy
- workerExtraBinds · method · L92-L98 — func (b *DockerBackend) workerExtraBinds(ctx context.Context) []string
- splitBindEntries · function · L102-L110 — func splitBindEntries(raw string) []string
- filterExtraBinds · function · L115-L143 — func filterExtraBinds(entries []string, p extraBindPolicy) []string
- parseBindRoots · function · L148-L165 — func parseBindRoots(raw string) []string
- hasControlChar · function · L168-L175 — func hasControlChar(s string) bool
- cleanExtraBindTarget · function · L182-L213 — func cleanExtraBindTarget(raw string) (string, string)
- normalizeExtraBind · function · L220-L322 — func normalizeExtraBind(entry string, p extraBindPolicy) (spec, reason string)
- posixPathWithin · function · L326-L336 — func posixPathWithin(root, p string) bool
- posixPathOverlaps · function · L340-L348 — func posixPathOverlaps(p string, existing []string) (string, bool)
- bindWithin · function · L353-L370 — func bindWithin(root, p string) bool
- underAllowRoot · function · L373-L380 — func underAllowRoot(host string, roots []string) (string, bool)
- pathOverlaps · function · L386-L394 — func pathOverlaps(p string, roots []string) (string, bool)
- socketByName · function · L398-L401 — func socketByName(host string) bool
- unsafeFileModeReason · function · L405-L417 — func unsafeFileModeReason(m os.FileMode) string
- dirHoldsUnsafeInode · function · L426-L440 — func dirHoldsUnsafeInode(dir string) string
