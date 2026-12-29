# android/split.go

- SplitMember · struct · L21-L28 — SplitMember
- SplitSet · struct · L35-L41 — SplitSet
- nestedAPKNames · function · L44-L54 — func nestedAPKNames(files map[string]*zip.File) []string
- parseSplitArchive · function · L62-L125 — func parseSplitArchive(apkPath string, size int64, sum string, files map[string]*zip.File, members []string) (*Surface, error)
- parsed · struct · L64-L67 — parsed
- parseNestedAPK · function · L129-L151 — func parseNestedAPK(zf *zip.File) (*Surface, error)
- splitMerge · struct · L154-L165 — splitMerge
- newSplitMerge · function · L167-L179 — func newSplitMerge() *splitMerge
- add · method · L181-L262 — func (m *splitMerge) add(s *Surface, prefix string)
- finish · method · L266-L350 — func (m *splitMerge) finish(dst *Surface)
- applyComponentCaps · method · L356-L396 — func (m *splitMerge) applyComponentCaps(dst *Surface)
