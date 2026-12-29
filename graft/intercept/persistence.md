# intercept/persistence.go

- IsPersistenceTool · function · L22-L24 — func IsPersistenceTool(name string) bool
- MatchPersistence · method · L30-L35 — func (i *Interceptor) MatchPersistence(toolName string, input []byte) (Decision, bool)
- matchBuiltinHumanApproval · method · L39-L66 — func (i *Interceptor) matchBuiltinHumanApproval(toolName string, input []byte) (Decision, bool)
- persistenceDecision · function · L68-L86 — func persistenceDecision(r compiledRule) Decision
