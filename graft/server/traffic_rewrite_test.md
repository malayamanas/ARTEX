# server/traffic_rewrite_test.go

- cleanRewriteRules · function · L25-L37 — func cleanRewriteRules(t *testing.T, pg *db.DB)
- rewriteServer · function · L41-L73 — func rewriteServer(t *testing.T) (*Server, func(auth bool, method, path, body string) *httptest.ResponseRecorder)
- rewriteRuleJSON · struct · L75-L90 — rewriteRuleJSON
- decodeRewriteRuleJSON · function · L92-L102 — func decodeRewriteRuleJSON(t *testing.T, resp *httptest.ResponseRecorder) rewriteRuleJSON
- listRewriteRules · function · L104-L112 — func listRewriteRules(t *testing.T, request func(bool, string, string, string) *httptest.ResponseRecorder) (rules []rewriteRuleJSON, raw string)
- sentToTarget · function · L116-L119 — func sentToTarget(s *Server) rewrite.Request
- TestRewriteRulesRequireAuth · function · L121-L131 — func TestRewriteRulesRequireAuth(t *testing.T)
- TestRewriteRulesCRUD · function · L133-L247 — func TestRewriteRulesCRUD(t *testing.T)
- TestRewriteRulesKeptValueHostChange400 · function · L251-L285 — func TestRewriteRulesKeptValueHostChange400(t *testing.T)
- TestRewriteRulesKeptValuesFollowReorder · function · L290-L309 — func TestRewriteRulesKeptValuesFollowReorder(t *testing.T)
- TestRewriteRulesKeptValueAmbiguous400 · function · L313-L339 — func TestRewriteRulesKeptValueAmbiguous400(t *testing.T)
- TestRewriteRulesValidation400 · function · L343-L415 — func TestRewriteRulesValidation400(t *testing.T)
- TestRewriteRulesLimits · function · L418-L453 — func TestRewriteRulesLimits(t *testing.T)
- TestRewriteRulesLoadedAtStartup · function · L457-L492 — func TestRewriteRulesLoadedAtStartup(t *testing.T)
