# server/skill_frontmatter_rewrite_test.go

- frontmatterMap · function · L43-L54 — func frontmatterMap(t *testing.T, md string) map[string]any
- checkRewrite · function · L58-L75 — func checkRewrite(t *testing.T, in, out string, want map[string]any)
- TestRewriteSkillFrontmatterMultiline · function · L77-L113 — func TestRewriteSkillFrontmatterMultiline(t *testing.T)
- TestRewriteSkillFrontmatterNoChange · function · L116-L126 — func TestRewriteSkillFrontmatterNoChange(t *testing.T)
- TestRewriteSkillFrontmatterIndentedDelimiter · function · L130-L140 — func TestRewriteSkillFrontmatterIndentedDelimiter(t *testing.T)
- TestRewriteSkillFrontmatterUnindentedContinuation · function · L144-L166 — func TestRewriteSkillFrontmatterUnindentedContinuation(t *testing.T)
- TestRewriteSkillFrontmatterEntryBoundaries · function · L169-L199 — func TestRewriteSkillFrontmatterEntryBoundaries(t *testing.T)
- TestRewriteSkillFrontmatterUnindentedComment · function · L202-L212 — func TestRewriteSkillFrontmatterUnindentedComment(t *testing.T)
- TestRewriteSkillFrontmatterRefusesUnsafeLayouts · function · L215-L231 — func TestRewriteSkillFrontmatterRefusesUnsafeLayouts(t *testing.T)
- TestRewriteSkillFrontmatterQuotesValues · function · L234-L248 — func TestRewriteSkillFrontmatterQuotesValues(t *testing.T)
- TestRewriteSkillFrontmatterAcceptsEmptyHeaderAndNaN · function · L250-L261 — func TestRewriteSkillFrontmatterAcceptsEmptyHeaderAndNaN(t *testing.T)
- TestRewriteSkillFrontmatterMCPNamesSurviveTheLoader · function · L264-L282 — func TestRewriteSkillFrontmatterMCPNamesSurviveTheLoader(t *testing.T)
