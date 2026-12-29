# agent/egress_denials.go

- EgressDeniedHost · struct · L15-L22 — EgressDeniedHost
- SetEgressDenials · method · L26-L26 — func (p *Planner) SetEgressDenials(fn func(taskID int64) []EgressDeniedHost)
- egressDenialsBlock · method · L34-L39 — func (p *Planner) egressDenialsBlock(taskID int64, env dataEnvelope) string
- EgressDenialHost · function · L49-L72 — func EgressDenialHost(raw string) (string, bool)
- renderEgressDenials · function · L78-L139 — func renderEgressDenials(hosts []EgressDeniedHost, env dataEnvelope) string
