# server/skill_zip.go

- zipMethodName · function · L56-L61 — func zipMethodName(m uint16) string
- newSkillZipReader · function · L65-L77 — func newSkillZipReader(buf []byte) (*zip.Reader, error)
- skillZipEntry · struct · L81-L84 — skillZipEntry
- skillZipEntries · function · L88-L102 — func skillZipEntries(zr *zip.Reader) []skillZipEntry
- zipEntryName · function · L108-L116 — func zipEntryName(f *zip.File) string
- zipNameKey · function · L124-L130 — func zipNameKey(name string) string
- checkSkillZipBounds · function · L143-L174 — func checkSkillZipBounds(entries []skillZipEntry) error
- checkSkillZipMethods · function · L178-L200 — func checkSkillZipMethods(entries []skillZipEntry) error
