# intercept/export_test.go

- DialGate · struct · L13-L16 — DialGate
- NewDialGate · function · L18-L21 — func NewDialGate(t *testing.T) *DialGate
- Ctx · method · L24-L24 — func (d *DialGate) Ctx() context.Context
- Pin · method · L26-L26 — func (d *DialGate) Pin(host string, port int, ips ...string)
- Resolve · method · L28-L28 — func (d *DialGate) Resolve(host string, ips ...string)
- Exempt · method · L30-L32 — func (d *DialGate) Exempt(urls ...string)
- Calls · method · L35-L35 — func (d *DialGate) Calls() []string
- GrantDomain · method · L39-L47 — func (d *DialGate) GrantDomain(domains ...string)
- Revoke · method · L50-L50 — func (d *DialGate) Revoke(host string, port int)
- StoreExemptions · method · L54-L58 — func (d *DialGate) StoreExemptions(list ...db.TargetExemption)
- BlockDomain · method · L62-L70 — func (d *DialGate) BlockDomain(names ...string)
