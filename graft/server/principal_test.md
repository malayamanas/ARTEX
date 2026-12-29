# server/principal_test.go

- principalFixture · struct · L29-L35 — principalFixture
- memPrincipalFixture · function · L37-L60 — func memPrincipalFixture(t *testing.T) *principalFixture
- pgPrincipalFixture · function · L62-L95 — func pgPrincipalFixture(t *testing.T) *principalFixture
- session · method · L98-L108 — func (f *principalFixture) session(t *testing.T, u *db.User, rowExp time.Time) string
- signed · function · L111-L118 — func signed(t *testing.T, key []byte, c sessionClaims) string
- claimsFor · function · L121-L126 — func claimsFor(sub, jti string, pwd int64, iat, exp time.Time) sessionClaims
- getMe · function · L130-L138 — func getMe(s *Server, authorization string) *httptest.ResponseRecorder
- meBody · function · L142-L161 — func meBody(t *testing.T, w *httptest.ResponseRecorder) meResponse
- TestPrincipalTokenTable · function · L166-L170 — func TestPrincipalTokenTable(t *testing.T)
- runPrincipalTable · function · L172-L293 — func runPrincipalTable(t *testing.T, f *principalFixture)
- TestPrincipalNotSetByRequest · function · L297-L374 — func TestPrincipalNotSetByRequest(t *testing.T)
- TestPrincipalPerRequestConcurrent · function · L379-L409 — func TestPrincipalPerRequestConcurrent(t *testing.T)
- TestRequirePermDoesNotCheckAgain · function · L416-L456 — func TestRequirePermDoesNotCheckAgain(t *testing.T)
- TestRequirePermResolvesExemptPath · function · L461-L498 — func TestRequirePermResolvesExemptPath(t *testing.T)
- TestChangePasswordNeedsPrincipalUser · function · L503-L549 — func TestChangePasswordNeedsPrincipalUser(t *testing.T)
- TestStreamsNeedPrincipal · function · L556-L592 — func TestStreamsNeedPrincipal(t *testing.T)
- TestPrincipalRejectsNoJTITokenAfterRestart · function · L594-L798 — func TestPrincipalRejectsNoJTITokenAfterRestart(t *testing.T)
