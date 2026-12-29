# server/auth_epoch_test.go

- TestPasswordVersionClaim · function · L16-L50 — func TestPasswordVersionClaim(t *testing.T)
- TestChangePasswordRevokesOldTokenAndKeepsItWhenSaveFails · function · L52-L151 — func TestChangePasswordRevokesOldTokenAndKeepsItWhenSaveFails(t *testing.T)
- TestUnreadablePasswordVersionRejectsSessions · function · L153-L187 — func TestUnreadablePasswordVersionRejectsSessions(t *testing.T)
- TestLoginRereadsPasswordVersionWhenUnreadable · function · L189-L252 — func TestLoginRereadsPasswordVersionWhenUnreadable(t *testing.T)
- TestAbsentPasswordVersionKeepsSessions · function · L254-L277 — func TestAbsentPasswordVersionKeepsSessions(t *testing.T)
- TestStreamLogsStopsWhenPasswordVersionChanges · function · L279-L311 — func TestStreamLogsStopsWhenPasswordVersionChanges(t *testing.T)
- requestWithToken · function · L313-L317 — func requestWithToken(method, target, token string) *http.Request
- flushNotify · struct · L319-L322 — flushNotify
- Flush · method · L324-L329 — func (f *flushNotify) Flush()
