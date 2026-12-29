# agent/network_access_test.go

- networkScopeRecorder · struct · L16-L19 — networkScopeRecorder
- TestNetworkAccessDeniedDoesNotCreateApprovalRequest · function · L21-L44 — func TestNetworkAccessDeniedDoesNotCreateApprovalRequest(t *testing.T)
- AddAgentScope · method · L46-L50 — func (s *networkScopeRecorder) AddAgentScope(id int64, kind, value, reason, source string) (db.TaskScope, error)
- TestNetworkAccessIntentAndAuthority · function · L52-L91 — func TestNetworkAccessIntentAndAuthority(t *testing.T)
- TestNetworkAccessRejectsForgedIdentityAndBroadInputs · function · L93-L130 — func TestNetworkAccessRejectsForgedIdentityAndBroadInputs(t *testing.T)
- TestNetworkAccessUnavailablePolicyDoesNotRequest · function · L132-L152 — func TestNetworkAccessUnavailablePolicyDoesNotRequest(t *testing.T)
- TestNetworkScopeRefreshRebuildsDomainPolicy · function · L154-L186 — func TestNetworkScopeRefreshRebuildsDomainPolicy(t *testing.T)
- TestNetworkScopeRefreshKeepsUpstreamResolver · function · L190-L225 — func TestNetworkScopeRefreshKeepsUpstreamResolver(t *testing.T)
- TestNetworkScopeReloadForDNSAndHardDenies · function · L227-L254 — func TestNetworkScopeReloadForDNSAndHardDenies(t *testing.T)
- TestNetworkAccessNeverDeniedAndIDN · function · L256-L279 — func TestNetworkAccessNeverDeniedAndIDN(t *testing.T)
