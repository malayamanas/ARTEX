# server/py_exec_test.go

- needPython · function · L28-L33 — func needPython(t *testing.T)
- pyExecRun · function · L37-L62 — func pyExecRun(t *testing.T, g *gateServer, task *Task, codes ...string) (int64, []string)
- pyExecPID · function · L64-L73 — func pyExecPID(t *testing.T, g *gateServer, task *Task) int
- TestPyExecLivesAsLongAsTheTaskRuns · function · L77-L119 — func TestPyExecLivesAsLongAsTheTaskRuns(t *testing.T)
- TestPyExecTrafficBelongsToTheCallingIntent · function · L123-L185 — func TestPyExecTrafficBelongsToTheCallingIntent(t *testing.T)
- TestPyExecIsOfferedToTheModelUnlessOff · function · L189-L230 — func TestPyExecIsOfferedToTheModelUnlessOff(t *testing.T)
- TestPyExecOffIsNotBroughtBackByTheCatalog · function · L234-L252 — func TestPyExecOffIsNotBroughtBackByTheCatalog(t *testing.T)
