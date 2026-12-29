# server/skill_zip_bounds_test.go

- rawEntry · struct · L14-L18 — rawEntry
- buildBoundedZip · function · L20-L40 — func buildBoundedZip(t *testing.T, entries []rawEntry) []byte
- checkZip · function · L42-L49 — func checkZip(t *testing.T, raw []byte) error
- TestSkillZipRefusesAnOversizedArchive · function · L53-L68 — func TestSkillZipRefusesAnOversizedArchive(t *testing.T)
- TestSkillZipRefusesDuplicateAndUnsafeNames · function · L72-L86 — func TestSkillZipRefusesDuplicateAndUnsafeNames(t *testing.T)
- TestSkillZipAcceptsAnOrdinaryArchive · function · L89-L97 — func TestSkillZipAcceptsAnOrdinaryArchive(t *testing.T)
- TestSkillZipRefusesFoldedDuplicateNames · function · L101-L109 — func TestSkillZipRefusesFoldedDuplicateNames(t *testing.T)
- TestSkillZipRefusesWindowsEquivalentNames · function · L114-L122 — func TestSkillZipRefusesWindowsEquivalentNames(t *testing.T)
