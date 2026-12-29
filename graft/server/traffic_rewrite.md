# server/traffic_rewrite.go

- rewriteActionDTO · struct · L28-L35 — rewriteActionDTO
- rewriteRuleReq · struct · L37-L45 — rewriteRuleReq
- rewriteRuleDTO · struct · L47-L62 — rewriteRuleDTO
- decodeRewriteRule · function · L70-L76 — func decodeRewriteRule(row db.TrafficRewriteRule) (rewrite.Rule, error)
- encodeRewriteRule · function · L78-L82 — func encodeRewriteRule(r rewrite.Rule) db.TrafficRewriteRule
- rule · method · L91-L121 — func (req rewriteRuleReq) rule(stored *rewrite.Rule) (rewrite.Rule, error)
- rewriteRuleDTO · method · L124-L148 — func (m *Manager) rewriteRuleDTO(row db.TrafficRewriteRule) rewriteRuleDTO
- reloadRewriteRules · method · L153-L178 — func (m *Manager) reloadRewriteRules()
- rewriteWriteErr · function · L181-L190 — func rewriteWriteErr(w http.ResponseWriter, err error)
- rewriteInvalid · function · L192-L192 — func rewriteInvalid(err error) error
- rewriteListRules · method · L194-L209 — func (s *Server) rewriteListRules(w http.ResponseWriter, r *http.Request)
- rewriteCreateRule · method · L213-L239 — func (s *Server) rewriteCreateRule(w http.ResponseWriter, r *http.Request)
- rewriteUpdateRule · method · L241-L277 — func (s *Server) rewriteUpdateRule(w http.ResponseWriter, r *http.Request)
- rewriteDeleteRule · method · L279-L296 — func (s *Server) rewriteDeleteRule(w http.ResponseWriter, r *http.Request)
- rewriteToggleRule · method · L298-L337 — func (s *Server) rewriteToggleRule(w http.ResponseWriter, r *http.Request)
