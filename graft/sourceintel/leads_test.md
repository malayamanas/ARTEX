# sourceintel/leads_test.go

- extractFiles · function · L13-L24 — func extractFiles(t *testing.T, files map[string]string) *Surface
- leadLines · function · L27-L40 — func leadLines(s *Surface) []string
- checkLeads · function · L42-L50 — func checkLeads(t *testing.T, s *Surface, want ...string)
- TestLeadsOfEachFramework · function · L52-L377 — func TestLeadsOfEachFramework(t *testing.T)
- TestLeadParameters · function · L380-L450 — func TestLeadParameters(t *testing.T)
- TestLeadsSkipComments · function · L453-L512 — func TestLeadsSkipComments(t *testing.T)
- TestLeadsInDoubt · function · L515-L657 — func TestLeadsInDoubt(t *testing.T)
- TestLeadOfAMissingGuard · function · L659-L677 — func TestLeadOfAMissingGuard(t *testing.T)
- TestLeadsOfHostileSource · function · L680-L732 — func TestLeadsOfHostileSource(t *testing.T)
- TestLeadOfTwoMethods · function · L735-L768 — func TestLeadOfTwoMethods(t *testing.T)
- TestLeadsOfADocument · function · L771-L785 — func TestLeadsOfADocument(t *testing.T)
- TestLeadsOfADocumentWithoutFunctions · function · L789-L807 — func TestLeadsOfADocumentWithoutFunctions(t *testing.T)
- TestSurfacePaths · function · L809-L835 — func TestSurfacePaths(t *testing.T)
- TestLeadOrder · function · L837-L853 — func TestLeadOrder(t *testing.T)
- TestSinkFunctionAndParam · function · L857-L892 — func TestSinkFunctionAndParam(t *testing.T)
