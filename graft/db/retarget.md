# db/retarget.go

- RetargetResult · struct · L17-L26 — RetargetResult
- replaceHostCaseInsensitive · function · L28-L45 — func replaceHostCaseInsensitive(text, oldHost, newHost string) (string, bool)
- MentionsHost · function · L49-L51 — func MentionsHost(text, host string) bool
- wholeHostMatches · function · L68-L96 — func wholeHostMatches(text, host string) [][]int
- retargetGoal · function · L101-L109 — func retargetGoal(goal, oldHost, newHost, newBaseURL string) string
- hostLabelByte · function · L111-L113 — func hostLabelByte(c byte) bool
- RetargetTask · method · L118-L295 — func (d *DB) RetargetTask(ctx context.Context, taskID int64, oldHost, newBaseURL string) (*RetargetResult, error)
- goalUpd · struct · L166-L169 — goalUpd
- cUpd · struct · L206-L209 — cUpd
- closeRetiredTargetRequests · function · L299-L333 — func closeRetiredTargetRequests(tx *sql.Tx, taskID int64, oldHost string) error
