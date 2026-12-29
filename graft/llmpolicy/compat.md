# llmpolicy/compat.go

- HTTPStatus · function · L17-L27 — func HTTPStatus(message string) int
- isTokenWordByte · function · L29-L31 — func isTokenWordByte(b byte) bool
- findToken · function · L35-L49 — func findToken(s, token string) int
- tokenIndexes · function · L51-L66 — func tokenIndexes(s, token string) []int
- closestMode · function · L124-L142 — func closestMode(clause string, from, to int) string
- clauseRejectsBetweenTools · function · L144-L182 — func clauseRejectsBetweenTools(clause string) bool
- positiveBetweenToolsInstruction · function · L188-L224 — func positiveBetweenToolsInstruction(msg string) bool
- IsThinkingBetweenToolsError · function · L233-L253 — func IsThinkingBetweenToolsError(err error) bool
- ThinkingCompatibilityRetriedError · struct · L259-L259 — ThinkingCompatibilityRetriedError
- Error · method · L261-L261 — func (e *ThinkingCompatibilityRetriedError) Error() string
- Unwrap · method · L262-L262 — func (e *ThinkingCompatibilityRetriedError) Unwrap() error
- MarkThinkingCompatibilityRetried · function · L266-L271 — func MarkThinkingCompatibilityRetried(err error) error
- IsThinkingCompatibilityRetried · function · L274-L277 — func IsThinkingCompatibilityRetried(err error) bool
