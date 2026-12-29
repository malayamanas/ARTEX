# server/task_archive_symlink_unix_test.go

- sameSizeAsSecret · function · L23-L25 — func sameSizeAsSecret(fill string) string
- archiveSymlinkFixture · function · L29-L47 — func archiveSymlinkFixture(t *testing.T) (payload, outside string)
- swapBeforeOpen · function · L50-L62 — func swapBeforeOpen(t *testing.T, at string, swap func() error)
- readArchiveEntries · function · L65-L93 — func readArchiveEntries(t *testing.T, path string) map[string]string
- packSwapped · function · L97-L112 — func packSwapped(t *testing.T, payload string, unexpected string)
- TestTaskArchivePackageDirSwappedForOutsideSymlink · function · L116-L126 — func TestTaskArchivePackageDirSwappedForOutsideSymlink(t *testing.T)
- TestTaskArchivePackageFileSwappedForOutsideSymlink · function · L129-L139 — func TestTaskArchivePackageFileSwappedForOutsideSymlink(t *testing.T)
- TestTaskArchivePackageDirSwappedForDotDotSymlink · function · L142-L152 — func TestTaskArchivePackageDirSwappedForDotDotSymlink(t *testing.T)
- TestTaskArchivePackageDirSwappedBeforeDescent · function · L158-L179 — func TestTaskArchivePackageDirSwappedBeforeDescent(t *testing.T)
- TestTaskArchivePackageDirSwappedForInsideSymlink · function · L184-L208 — func TestTaskArchivePackageDirSwappedForInsideSymlink(t *testing.T)
- TestTaskArchivePackageSkipsOutsideSymlinks · function · L212-L234 — func TestTaskArchivePackageSkipsOutsideSymlinks(t *testing.T)
- TestTaskArchivePackageKeepsNonUTF8Names · function · L239-L261 — func TestTaskArchivePackageKeepsNonUTF8Names(t *testing.T)
- TestTaskArchiveExtractRefusesLinksAndNestedTraversal · function · L265-L339 — func TestTaskArchiveExtractRefusesLinksAndNestedTraversal(t *testing.T)
- entry · struct · L266-L269 — entry
