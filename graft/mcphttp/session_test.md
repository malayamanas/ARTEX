# mcphttp/session_test.go

- sessionServer · struct · L17-L27 — sessionServer
- ServeHTTP · method · L29-L69 — func (s *sessionServer) ServeHTTP(w http.ResponseWriter, r *http.Request)
- set · method · L71-L75 — func (s *sessionServer) set(f func())
- newSessionClient · function · L77-L85 — func newSessionClient(t *testing.T) (*sessionServer, *Client)
- TestExpiredSessionIsRenewed · function · L88-L105 — func TestExpiredSessionIsRenewed(t *testing.T)
- TestFailedSessionRenewalIsRetriedByTheNextCall · function · L108-L118 — func TestFailedSessionRenewalIsRetriedByTheNextCall(t *testing.T)
- TestExpiredSessionIsRenewedOnce · function · L121-L132 — func TestExpiredSessionIsRenewedOnce(t *testing.T)
- TestCancelledCallDoesNotWaitForRenewal · function · L135-L158 — func TestCancelledCallDoesNotWaitForRenewal(t *testing.T)
- TestRenewalWaitRespectsConfiguredTimeout · function · L162-L181 — func TestRenewalWaitRespectsConfiguredTimeout(t *testing.T)
- TestFailedRenewalReleasesAllocatedSession · function · L185-L205 — func TestFailedRenewalReleasesAllocatedSession(t *testing.T)
