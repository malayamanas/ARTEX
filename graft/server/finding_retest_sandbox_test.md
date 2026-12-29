# server/finding_retest_sandbox_test.go

- newSandboxRetestServer · function · L25-L34 — func newSandboxRetestServer(t *testing.T) (*Server, int64, *stubSandboxClient)
- retestToolReply · function · L36-L40 — func retestToolReply(name, input string) (llm.Message, string, llm.Usage, error)
- launchSandboxRetest · function · L42-L55 — func launchSandboxRetest(t *testing.T, s *Server, fid int64) db.FindingRetest
- TestRetestSandboxSharesWorkspaceAndApprovedScope · function · L57-L145 — func TestRetestSandboxSharesWorkspaceAndApprovedScope(t *testing.T)
- TestRetestSandboxNoSourceTaskDeniesEgress · function · L147-L169 — func TestRetestSandboxNoSourceTaskDeniesEgress(t *testing.T)
- TestRetestSandboxPreparationFailsClosed · function · L171-L214 — func TestRetestSandboxPreparationFailsClosed(t *testing.T)
- retestCleanupClient · struct · L216-L220 — retestCleanupClient
- Delete · method · L222-L230 — func (c *retestCleanupClient) Delete(ctx context.Context, id string) (sandbox.DeleteResponse, error)
- TestRetestSandboxCancellationDrainsCleanup · function · L232-L286 — func TestRetestSandboxCancellationDrainsCleanup(t *testing.T)
- TestRetestSandboxModelFailureAndSealedFollowup · function · L288-L317 — func TestRetestSandboxModelFailureAndSealedFollowup(t *testing.T)
- TestRetestSandboxDoesNotInheritPathGrants · function · L319-L352 — func TestRetestSandboxDoesNotInheritPathGrants(t *testing.T)
