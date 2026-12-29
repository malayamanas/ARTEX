# server/task_intercept.go

- taskInterceptRuleReq · struct · L14-L20 — taskInterceptRuleReq
- validateTaskInterceptRuleReq · function · L24-L37 — func validateTaskInterceptRuleReq(req *taskInterceptRuleReq) error
- buildTaskInterceptRules · function · L41-L60 — func buildTaskInterceptRules(reqs []taskInterceptRuleReq) ([]db.TaskInterceptRuleInput, error)
- taskInterceptListRules · method · L62-L81 — func (s *Server) taskInterceptListRules(w http.ResponseWriter, r *http.Request)
- taskInterceptCreateRule · method · L83-L108 — func (s *Server) taskInterceptCreateRule(w http.ResponseWriter, r *http.Request)
- taskInterceptUpdateRule · method · L110-L140 — func (s *Server) taskInterceptUpdateRule(w http.ResponseWriter, r *http.Request)
- taskInterceptDeleteRule · method · L142-L163 — func (s *Server) taskInterceptDeleteRule(w http.ResponseWriter, r *http.Request)
- taskInterceptToggleRule · method · L165-L192 — func (s *Server) taskInterceptToggleRule(w http.ResponseWriter, r *http.Request)
