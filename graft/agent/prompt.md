# agent/prompt.go

- SetPromptOverride · function · L21-L25 — func SetPromptOverride(f func(agentKey string) (string, bool))
- PromptOverride · function · L28-L32 — func PromptOverride() func(agentKey string) (string, bool)
- PlannerVars · struct · L37-L37 — PlannerVars
- WorkerVars · struct · L38-L38 — WorkerVars
- MainVars · struct · L39-L39 — MainVars
- GoalsVars · struct · L40-L40 — GoalsVars
- nowStr · function · L46-L46 — func nowStr() string
- renderSystem · function · L58-L73 — func renderSystem(agentKey, def string, vars any) string
- renderTmpl · function · L75-L85 — func renderTmpl(tmpl string, vars any) (string, error)
