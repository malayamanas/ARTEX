# chatbridge/router.go

- Access · struct · L27-L34 — Access
- Request · struct · L37-L48 — Request
- CallbackFunc · type · L51-L51 — CallbackFunc func(ctx context.Context, req Request) CallbackReply
- CallbackReply · struct · L54-L60 — CallbackReply
- CommandFunc · type · L64-L64 — CommandFunc func(ctx context.Context, req Request) string
- Command · struct · L67-L72 — Command
- Decision · type · L75-L75 — Decision int
- String · method · L85-L98 — func (d Decision) String() string
- Router · struct · L102-L120 — Router
- Route · method · L124-L167 — func (r *Router) Route(ctx context.Context, kind string, acc Access, u Update) (Decision, string)
- RouteCallback · method · L174-L189 — func (r *Router) RouteCallback(ctx context.Context, kind string, acc Access, u Update) (Decision, CallbackReply)
- refuse · method · L196-L214 — func (r *Router) refuse(key, text string) (Decision, string)
- KeepRefusals · method · L219-L231 — func (r *Router) KeepRefusals(prev *Router)
- help · method · L233-L251 — func (r *Router) help() string
- parseCommand · function · L255-L273 — func parseCommand(text, botUserName string) (name, args string, forOther bool)
- contains · function · L275-L277 — func contains(list []string, v string) bool
