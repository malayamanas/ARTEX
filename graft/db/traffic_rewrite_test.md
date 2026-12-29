# db/traffic_rewrite_test.go

- openRewriteRules · function · L25-L42 — func openRewriteRules(t *testing.T) *DB
- rewriteRule · function · L44-L47 — func rewriteRule(name string, enabled bool) TrafficRewriteRule
- rawRewriteRule · function · L49-L55 — func rawRewriteRule(t *testing.T, d *DB, id int64) (matchers, actions string)
- assertRewriteRuleSealed · function · L59-L83 — func assertRewriteRuleSealed(t *testing.T, d *DB, id int64)
- TestTrafficRewriteRuleCRUDSealed · function · L85-L183 — func TestTrafficRewriteRuleCRUDSealed(t *testing.T)
- TestTrafficRewriteRuleLimits · function · L186-L240 — func TestTrafficRewriteRuleLimits(t *testing.T)
- TestTrafficRewriteRuleBackfillAndKeyChecks · function · L244-L318 — func TestTrafficRewriteRuleBackfillAndKeyChecks(t *testing.T)
