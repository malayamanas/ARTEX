# intercept/target_idn_test.go

- TestTargetAndRuleCanonicalizationMatch · function · L14-L32 — func TestTargetAndRuleCanonicalizationMatch(t *testing.T)
- TestRuleAndTargetSpellingsMeet · function · L36-L56 — func TestRuleAndTargetSpellingsMeet(t *testing.T)
- fakeIDNBlockStore · struct · L58-L60 — fakeIDNBlockStore
- BlockRules · method · L62-L64 — func (f fakeIDNBlockStore) BlockRules(db.TargetScopeRef) ([]db.AssetInterceptRule, error)
- TaskAllowRules · method · L65-L67 — func (f fakeIDNBlockStore) TaskAllowRules(db.TargetScopeRef) ([]db.AssetInterceptRule, error)
- ScopePins · method · L68-L68 — func (f fakeIDNBlockStore) ScopePins(db.TargetScopeRef) ([]*db.TargetPin, error)
- EgressGrants · method · L69-L71 — func (f fakeIDNBlockStore) EgressGrants(db.TargetScopeRef) ([]db.ScopeEgress, error)
- Exemptions · method · L72-L72 — func (f fakeIDNBlockStore) Exemptions() ([]db.TargetExemption, string, error)
- LogDecision · method · L73-L73 — func (f fakeIDNBlockStore) LogDecision(db.TargetDecision) error
- TestIDNBlockRuleWithRefusedLabel · function · L75-L114 — func TestIDNBlockRuleWithRefusedLabel(t *testing.T)
