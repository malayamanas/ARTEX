# server/task_control.go

- taskControlResult · struct · L20-L25 — taskControlResult
- intentControlResult · struct · L27-L31 — intentControlResult
- parsedTaskID · struct · L35-L38 — parsedTaskID
- normalizeBatchTaskIDs · function · L43-L65 — func normalizeBatchTaskIDs(raw []string) []parsedTaskID
- batchControlItem · struct · L67-L73 — batchControlItem
- resumeAdmissionMode · method · L75-L90 — func (s *Server) resumeAdmissionMode(t *Task) string
- lockTaskControl · method · L95-L119 — func (s *Server) lockTaskControl(t *Task, action string) (func(), error)
- doneWithOpenGoal · method · L127-L133 — func (s *Server) doneWithOpenGoal(t *Task) bool
- applyTaskControl · method · L139-L141 — func (s *Server) applyTaskControl(t *Task, action string) (taskControlResult, error)
- applyTaskControlWithCause · method · L143-L145 — func (s *Server) applyTaskControlWithCause(t *Task, action string, pauseCause error) (taskControlResult, error)
- applyTaskControlWithCauseCheck · method · L151-L294 — func (s *Server) applyTaskControlWithCauseCheck(t *Task, action string, pauseCause error, check func() error) (taskControlResult, error)
- cleanupMirroredStop · method · L318-L327 — func (s *Server) cleanupMirroredStop(ctx context.Context, t *Task, pause bool, chatTurn, token uint64)
- mirrorPersistedStop · method · L341-L352 — func (s *Server) mirrorPersistedStop(t *Task)
- cleanupMirroredStopLocked · method · L356-L404 — func (s *Server) cleanupMirroredStopLocked(t *Task, pause bool, chatTurn, token uint64)
- intentSummaryOf · function · L407-L418 — func intentSummaryOf(n *db.Node) string
- applyIntentControl · method · L420-L504 — func (s *Server) applyIntentControl(ctx context.Context, t *Task, iid int64, action, reason, mode string) (intentControlResult, error)
- controlTasksBatch · method · L506-L548 — func (s *Server) controlTasksBatch(w http.ResponseWriter, r *http.Request)
