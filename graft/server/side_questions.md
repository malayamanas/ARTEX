# server/side_questions.go

- sideRun · struct · L27-L32 — sideRun
- sideQuestionState · struct · L33-L42 — sideQuestionState
- sideModel · function · L44-L48 — func sideModel(cfg agent.Config, id int64, name string) sidequestion.Model
- bindSideProvider · function · L50-L52 — func bindSideProvider(p llm.Provider, cfg agent.Config, id int64, name string) llm.Provider
- initSideQuestions · method · L54-L92 — func (s *Server) initSideQuestions()
- flushSideSnapshots · method · L94-L121 — func (s *Server) flushSideSnapshots()
- sideSnapshot · method · L123-L131 — func (s *Server) sideSnapshot(ctx context.Context, p sidequestion.Parent) (*sidequestion.Snapshot, error)
- cancelSideWhere · method · L133-L147 — func (s *Server) cancelSideWhere(match func(sidequestion.Parent) bool) []<-chan struct{}
- drainTaskSideQuestions · method · L151-L176 — func (s *Server) drainTaskSideQuestions(ctx context.Context, taskID string) error
- cancelWorkerSide · method · L178-L187 — func (s *Server) cancelWorkerSide(taskID string, expID, iid int64)
- sideProvider · method · L189-L209 — func (s *Server) sideProvider(model sidequestion.Model) (llm.Provider, error)
- sideParent · method · L211-L272 — func (s *Server) sideParent(w http.ResponseWriter, r *http.Request, kind string) (sidequestion.Parent, bool)
- registerSideRoutes · method · L274-L287 — func (s *Server) registerSideRoutes(mux *apiMux)
- handleSideQuestions · method · L289-L420 — func (s *Server) handleSideQuestions(w http.ResponseWriter, r *http.Request, p sidequestion.Parent)
- runSide · method · L422-L509 — func (s *Server) runSide(ctx context.Context, cancel context.CancelFunc, e sidequestion.Exchange, parent sidequestion.Parent, provider llm.Provider, snapshot sidequestion.Snapshot, agentQuestion string)
- cancelSideRequest · method · L511-L527 — func (s *Server) cancelSideRequest(w http.ResponseWriter, r *http.Request)
- sideEvents · method · L529-L599 — func (s *Server) sideEvents(w http.ResponseWriter, r *http.Request)
