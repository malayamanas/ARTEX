# server/task_pause_deadline_test.go

- TestTaskPauseReportsLocalCleanupFailure · function · L16-L37 — func TestTaskPauseReportsLocalCleanupFailure(t *testing.T)
- TestQueuedPauseCleanupAndWriteFailure · function · L39-L72 — func TestQueuedPauseCleanupAndWriteFailure(t *testing.T)
- TestPauseShiftsTaskDeadlineOnResume · function · L78-L142 — func TestPauseShiftsTaskDeadlineOnResume(t *testing.T)
- pausedPastDeadlineTask · function · L146-L174 — func pausedPastDeadlineTask(t *testing.T, s *Server) (*Task, int64)
- countPlannerResolves · function · L178-L185 — func countPlannerResolves(s *Server) *atomic.Int32
- taskDBStatus · function · L187-L194 — func taskDBStatus(t *testing.T, s *Server, id int64) string
- TestDeadlineCoordinatorDoesNotSettlePausedTask · function · L198-L216 — func TestDeadlineCoordinatorDoesNotSettlePausedTask(t *testing.T)
- TestRestoredPausedTaskPastDeadlineIsNotSettled · function · L220-L251 — func TestRestoredPausedTaskPastDeadlineIsNotSettled(t *testing.T)
- TestResumedTaskSettlesAtCreditedDeadline · function · L256-L324 — func TestResumedTaskSettlesAtCreditedDeadline(t *testing.T)
- TestDeadlineCoordinatorRearmedAfterDoneRevival · function · L331-L375 — func TestDeadlineCoordinatorRearmedAfterDoneRevival(t *testing.T)
- TestQueuedDoneRevivalSettlesAtDeadlineBeforeDequeue · function · L382-L469 — func TestQueuedDoneRevivalSettlesAtDeadlineBeforeDequeue(t *testing.T)
