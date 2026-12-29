# server/ask_operator.go

- toolAskOperator · method · L39-L105 — func (s *Server) toolAskOperator() actool.CoreTool
- commandTargets · function · L110-L113 — func commandTargets(s string) []intercept.Target
- goalTargets · function · L121-L141 — func goalTargets(goal string) []intercept.Target
- isHostByte · function · L143-L145 — func isHostByte(c byte) bool
- targetDerivedHosts · function · L152-L166 — func targetDerivedHosts(question string, goal []intercept.Target) []string
- askOperatorActivity · function · L172-L182 — func askOperatorActivity(text string, att []chatAttachment, derived []string) db.Activity
- askOperatorImageRel · function · L188-L211 — func askOperatorImageRel(taskDir, runName, src string) (string, error)
- askOperatorRejectSymlinks · function · L216-L235 — func askOperatorRejectSymlinks(root *os.Root, rel string) error
- openAskOperatorImage · function · L240-L253 — func openAskOperatorImage(root *os.Root, rel string, lst os.FileInfo) (*os.File, error)
- askOperatorUploadsRoot · function · L258-L271 — func askOperatorUploadsRoot(taskRoot *os.Root) (*os.Root, error)
- stageAskOperatorImage · function · L291-L373 — func stageAskOperatorImage(dataDir string, taskID, intentID int64, src string) ([]chatAttachment, error)
