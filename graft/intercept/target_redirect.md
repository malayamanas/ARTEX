# intercept/target_redirect.go

- RedirectCheck · function · L39-L51 — func RedirectCheck(toolName string) func(req *http.Request, via []*http.Request) error
- checkRedirectHop · function · L55-L87 — func checkRedirectHop(ctx context.Context, scope TargetScope, toolName, hop, from string) error
- redirectError · struct · L91-L94 — redirectError
- Error · method · L96-L107 — func (e *redirectError) Error() string
