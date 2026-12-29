# server/skill_upload_test.go

- TestValidSkillName · function · L21-L38 — func TestValidSkillName(t *testing.T)
- TestSkillRelPath · function · L40-L66 — func TestSkillRelPath(t *testing.T)
- nopWriteCloser · struct · L68-L68 — nopWriteCloser
- Close · method · L70-L70 — func (nopWriteCloser) Close() error
- zipFile · struct · L73-L78 — zipFile
- buildZip · function · L80-L105 — func buildZip(t *testing.T, files ...zipFile) []byte
- uploadZip · function · L108-L129 — func uploadZip(t *testing.T, skillDir string, filename string, data []byte) (*httptest.ResponseRecorder, map[string]any)
- TestUploadSkillZstdAndChineseNames · function · L135-L154 — func TestUploadSkillZstdAndChineseNames(t *testing.T)
- TestUploadSkillGBKNames · function · L158-L181 — func TestUploadSkillGBKNames(t *testing.T)
- TestUploadSkillUnsupportedMethod · function · L185-L197 — func TestUploadSkillUnsupportedMethod(t *testing.T)
- TestUploadSkillEncrypted · function · L199-L218 — func TestUploadSkillEncrypted(t *testing.T)
- TestUploadSkillRejectsTraversal · function · L221-L237 — func TestUploadSkillRejectsTraversal(t *testing.T)
- TestSkillNameFromFrontmatterQuoted · function · L239-L244 — func TestSkillNameFromFrontmatterQuoted(t *testing.T)
- TestUploadSkillPermissions · function · L248-L281 — func TestUploadSkillPermissions(t *testing.T)
