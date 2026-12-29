# server/task_templates.go

- taskTemplateRequest · struct · L21-L27 — taskTemplateRequest
- decodeTaskTemplateRequest · function · L31-L57 — func decodeTaskTemplateRequest(w http.ResponseWriter, r *http.Request, req *taskTemplateRequest) (map[string]struct{}, bool)
- validateTaskTemplateRequest · function · L59-L82 — func validateTaskTemplateRequest(req taskTemplateRequest) error
- writeTaskTemplateErr · function · L84-L97 — func writeTaskTemplateErr(w http.ResponseWriter, err error)
- pgListTaskTemplates · method · L99-L110 — func (s *Server) pgListTaskTemplates(w http.ResponseWriter, _ *http.Request)
- pgCreateTaskTemplate · method · L112-L142 — func (s *Server) pgCreateTaskTemplate(w http.ResponseWriter, r *http.Request)
- pgUpdateTaskTemplate · method · L144-L189 — func (s *Server) pgUpdateTaskTemplate(w http.ResponseWriter, r *http.Request)
- pgDeleteTaskTemplate · method · L191-L211 — func (s *Server) pgDeleteTaskTemplate(w http.ResponseWriter, r *http.Request)
- stringValue · function · L213-L218 — func stringValue(value *string) string
