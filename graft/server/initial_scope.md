# server/initial_scope.go

- isDisallowedGoalHost · function · L14-L21 — func isDisallowedGoalHost(host string) bool
- extractURLPathSuffix · function · L25-L41 — func extractURLPathSuffix(rest string) string
- isCIDRSuffix · function · L45-L66 — func isCIDRSuffix(rest string, hasPort bool) bool
- goalTargetCandidate · struct · L68-L74 — goalTargetCandidate
- parseInitialGoalTarget · function · L81-L199 — func parseInitialGoalTarget(goal string, appScopes map[string]bool, androidTask bool) (kind, value, targetURL string, ok bool)
- seedInitialOperatorScope · method · L205-L246 — func (s *Server) seedInitialOperatorScope(t *Task, goal string, hasCompanyScope bool)
