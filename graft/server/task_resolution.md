# server/task_resolution.go

- taskLLMResolution · struct · L10-L18 — taskLLMResolution
- resolutionFromProfile · method · L20-L42 — func (s *Server) resolutionFromProfile(p *db.LLMProfile, source string) taskLLMResolution
- resolveTaskRoleLLM · method · L47-L101 — func (s *Server) resolveTaskRoleLLM(t *Task, agentKey string) (taskLLMResolution, error)
- taskLLMResolutionHandler · method · L103-L123 — func (s *Server) taskLLMResolutionHandler(w http.ResponseWriter, r *http.Request)
