# intercept/target_exempt.go

- ValidateExemptionHost · function · L38-L69 — func ValidateExemptionHost(host string) error
- derivedExemptCtxKey · struct · L74-L74 — derivedExemptCtxKey
- SetDerivedExemptions · method · L83-L88 — func (i *Interceptor) SetDerivedExemptions(f func() []string)
- SetDerivedExemptionsContext · method · L93-L103 — func (i *Interceptor) SetDerivedExemptionsContext(f func(context.Context) []string)
- DerivedExemptions · method · L112-L114 — func (i *Interceptor) DerivedExemptions() []db.TargetExemption
- DerivedExemptionsContext · method · L118-L147 — func (i *Interceptor) DerivedExemptionsContext(ctx context.Context) []db.TargetExemption
- Exemptions · method · L150-L152 — func (i *Interceptor) Exemptions() ([]db.TargetExemption, string, error)
- SetExemptions · method · L159-L187 — func (i *Interceptor) SetExemptions(list []db.TargetExemption, changedBy string) ([]db.TargetExemption, string, error)
- exemptions · struct · L193-L198 — exemptions
- loadExemptions · method · L200-L202 — func (i *Interceptor) loadExemptions() (exemptions, error)
- loadExemptionsContext · method · L204-L222 — func (i *Interceptor) loadExemptionsContext(ctx context.Context) (exemptions, error)
- IsNonPublicAddr · function · L229-L235 — func IsNonPublicAddr(addr netip.Addr) bool
- voidsExemption · function · L242-L248 — func voidsExemption(ip string) bool
