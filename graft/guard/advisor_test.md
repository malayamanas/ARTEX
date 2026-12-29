# guard/advisor_test.go

- testAdvisor · struct · L19-L23 — testAdvisor
- advise · method · L25-L30 — func (a *testAdvisor) advise(_ context.Context, tool string, _ []byte) (string, bool)
- asked · method · L32-L36 — func (a *testAdvisor) asked() int
- TestAdvisorHoldsACallThatWouldRun · function · L41-L70 — func TestAdvisorHoldsACallThatWouldRun(t *testing.T)
- TestAdvisorNeverSeesABlockedCall · function · L74-L102 — func TestAdvisorNeverSeesABlockedCall(t *testing.T)
- TestAdvisorComesAfterTheTargetGate · function · L107-L146 — func TestAdvisorComesAfterTheTargetGate(t *testing.T)
- TestAdvisorIsNotAskedAboutAnAllowedCall · function · L149-L165 — func TestAdvisorIsNotAskedAboutAnAllowedCall(t *testing.T)
- TestAdvisorIsNotAskedAboutAnApprovedAsk · function · L170-L188 — func TestAdvisorIsNotAskedAboutAnApprovedAsk(t *testing.T)
