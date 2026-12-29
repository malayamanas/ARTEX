# server/change_password_limit_test.go

- changePasswordRequest · function · L18-L23 — func changePasswordRequest(remote, token string) *http.Request
- TestPasswordChangeWaitBlocksByIPAndToken · function · L25-L59 — func TestPasswordChangeWaitBlocksByIPAndToken(t *testing.T)
- changePasswordServer · function · L61-L105 — func changePasswordServer(t *testing.T, clk *fakeClock) (*Server, string, func(remote, old, neu string) *httptest.ResponseRecorder)
- TestChangePasswordRateLimitReturns429WithRetryAfter · function · L107-L129 — func TestChangePasswordRateLimitReturns429WithRetryAfter(t *testing.T)
- TestChangePasswordRateLimitFollowsStolenTokenAcrossIPs · function · L131-L143 — func TestChangePasswordRateLimitFollowsStolenTokenAcrossIPs(t *testing.T)
- TestChangePasswordSuccessResetsCounter · function · L145-L192 — func TestChangePasswordSuccessResetsCounter(t *testing.T)
- TestChangePasswordUnauthenticatedDoesNotCount · function · L194-L212 — func TestChangePasswordUnauthenticatedDoesNotCount(t *testing.T)
