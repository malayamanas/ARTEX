# server/task_resume_planning_test.go

- planningRows · function · L16-L23 — func planningRows(t *testing.T, g *gateServer, task *Task) int
- seedNeedsAttention · function · L27-L40 — func seedNeedsAttention(t *testing.T, g *gateServer, task *Task)
- TestResumePlanningRunningTask · function · L45-L63 — func TestResumePlanningRunningTask(t *testing.T)
- TestResumePlanningPausedTaskTakesFullResume · function · L68-L101 — func TestResumePlanningPausedTaskTakesFullResume(t *testing.T)
- TestResumePlanningQueuedTaskKeepsAdmissionBarrier · function · L107-L171 — func TestResumePlanningQueuedTaskKeepsAdmissionBarrier(t *testing.T)
- TestResumePlanningTerminalTaskConflict · function · L175-L189 — func TestResumePlanningTerminalTaskConflict(t *testing.T)
- TestResumeDoneTaskWithReopenedGoal · function · L196-L221 — func TestResumeDoneTaskWithReopenedGoal(t *testing.T)
- TestFailedPauseKeepsNeedsAttention · function · L227-L249 — func TestFailedPauseKeepsNeedsAttention(t *testing.T)
- TestOperatorResumeClearsNeedsAttention · function · L253-L274 — func TestOperatorResumeClearsNeedsAttention(t *testing.T)
- TestBatchControlRefusesResumePlanning · function · L277-L285 — func TestBatchControlRefusesResumePlanning(t *testing.T)
- TestAdmitDoneTaskWithOpenGoalRechecksAtAdmission · function · L292-L321 — func TestAdmitDoneTaskWithOpenGoalRechecksAtAdmission(t *testing.T)
- TestAdmitDoneTaskWithOpenGoalRefusesNonDone · function · L327-L346 — func TestAdmitDoneTaskWithOpenGoalRefusesNonDone(t *testing.T)
- TestResumeDoneTaskLocalCleanupFailureBlocks · function · L353-L392 — func TestResumeDoneTaskLocalCleanupFailureBlocks(t *testing.T)
- TestResumeDoneTaskWaitsForSandboxCleanup · function · L398-L431 — func TestResumeDoneTaskWaitsForSandboxCleanup(t *testing.T)
