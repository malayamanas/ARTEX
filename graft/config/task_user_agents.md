# config/task_user_agents.go

- TaskUserAgents · type · L23-L23 — TaskUserAgents map[string]AssessmentIdentity
- UnmarshalJSON · method · L25-L38 — func (a *TaskUserAgents) UnmarshalJSON(data []byte) error
- AssessmentIdentity · struct · L42-L45 — AssessmentIdentity
- UnmarshalJSON · method · L47-L82 — func (a *AssessmentIdentity) UnmarshalJSON(data []byte) error
- UserAgent · method · L85-L85 — func (a AssessmentIdentity) UserAgent() string
- AllowsOrigin · method · L88-L94 — func (a AssessmentIdentity) AllowsOrigin(u *url.URL) bool
- SameAssessmentOrigin · function · L97-L100 — func SameAssessmentOrigin(a, b *url.URL) bool
- assessmentOriginKey · function · L102-L141 — func assessmentOriginKey(u *url.URL) string
