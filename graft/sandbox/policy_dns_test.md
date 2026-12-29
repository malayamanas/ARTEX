# sandbox/policy_dns_test.go

- tableResolver · function · L13-L25 — func tableResolver(answers map[string][]string) func(context.Context, string) ([]netip.Addr, error)
- dnsPolicy · function · L27-L35 — func dnsPolicy(t *testing.T, cidrs []string, answers map[string][]string) *EgressPolicy
- TestCheckURLClassifiesDNSErrorAsResolutionFailure · function · L40-L54 — func TestCheckURLClassifiesDNSErrorAsResolutionFailure(t *testing.T)
- TestCheckURLDeniesDualAWithMetadata · function · L59-L73 — func TestCheckURLDeniesDualAWithMetadata(t *testing.T)
- TestCheckURLAllowsWhenEveryAnswerAllowed · function · L77-L87 — func TestCheckURLAllowsWhenEveryAnswerAllowed(t *testing.T)
- TestResolverFromContext · function · L90-L99 — func TestResolverFromContext(t *testing.T)
- TestCheckURLDNSDenialMessage · function · L104-L151 — func TestCheckURLDNSDenialMessage(t *testing.T)
- TestCheckURLDualStackAndIPv6Policy · function · L153-L242 — func TestCheckURLDualStackAndIPv6Policy(t *testing.T)
- TestHostInScopePreservesNeverPrefixes · function · L245-L268 — func TestHostInScopePreservesNeverPrefixes(t *testing.T)
