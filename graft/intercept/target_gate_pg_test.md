# intercept/target_gate_pg_test.go

- pgGate · function · L19-L24 — func pgGate(t *testing.T, d *db.DB) (*Interceptor, *fakeResolver)
- storedExemptions · function · L28-L38 — func storedExemptions(t *testing.T, d *db.DB, list ...db.TargetExemption)
- decidedRows · function · L41-L65 — func decidedRows(t *testing.T, d *db.DB, scope TargetScope) []*db.InterceptDetail
- fetchInput · function · L67-L67 — func fetchInput(url string) []byte
- approveAll · function · L70-L81 — func approveAll(t *testing.T, d *db.DB, ic *Interceptor, scope TargetScope)
- pinURL · function · L84-L96 — func pinURL(t *testing.T, d *db.DB, ic *Interceptor, scope TargetScope, url string)
- mustPass · function · L98-L103 — func mustPass(t *testing.T, what string, ic *Interceptor, scope TargetScope, url string)
- TestExemptionChangeIsLogged · function · L105-L167 — func TestExemptionChangeIsLogged(t *testing.T)
- TestExemptionFirstUseLoggedOnce · function · L171-L224 — func TestExemptionFirstUseLoggedOnce(t *testing.T)
- TestSeededExemptionIsVoidOnPrivateAddress · function · L228-L261 — func TestSeededExemptionIsVoidOnPrivateAddress(t *testing.T)
- TestAllowRuleDoesNotSatisfyGate · function · L265-L325 — func TestAllowRuleDoesNotSatisfyGate(t *testing.T)
- TestProxyTurnedOnAfterApprovalMakesPinNameOnly · function · L330-L375 — func TestProxyTurnedOnAfterApprovalMakesPinNameOnly(t *testing.T)
- TestApprovalNeverPinsEmptyAddressList · function · L379-L448 — func TestApprovalNeverPinsEmptyAddressList(t *testing.T)
- TestTargetBlockIsLoggedForConversation · function · L452-L482 — func TestTargetBlockIsLoggedForConversation(t *testing.T)
