# traffic/access_replay_test.go

- accessJWT · function · L12-L15 — func accessJWT(sub, sig string) string
- answer · function · L17-L19 — func answer(status int, body string, headers ...HARHeader) AccessAnswer
- TestCompareAccessClasses · function · L21-L73 — func TestCompareAccessClasses(t *testing.T)
- TestCompareMutation · function · L75-L104 — func TestCompareMutation(t *testing.T)
- TestAccessBaselineProblem · function · L106-L117 — func TestAccessBaselineProblem(t *testing.T)
- TestNewAccessAnswerDecodes · function · L119-L134 — func TestNewAccessAnswerDecodes(t *testing.T)
- TestSplitAccessHeaders · function · L136-L156 — func TestSplitAccessHeaders(t *testing.T)
- TestSameAccessAccount · function · L158-L178 — func TestSameAccessAccount(t *testing.T)
- TestAccessReplayRefusal · function · L180-L221 — func TestAccessReplayRefusal(t *testing.T)
- TestAccessRoutesHoldNoSecret · function · L223-L243 — func TestAccessRoutesHoldNoSecret(t *testing.T)
- TestAccessExchangeStaysInTheTask · function · L245-L279 — func TestAccessExchangeStaysInTheTask(t *testing.T)
