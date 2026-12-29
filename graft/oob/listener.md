# oob/listener.go

- Listener · struct · L18-L23 — Listener
- Start · function · L26-L52 — func Start(store *Store, addr string) (*Listener, error)
- StartFromEnv · function · L57-L67 — func StartFromEnv(store *Store) (*Listener, Config, bool, error)
- Addr · method · L70-L75 — func (l *Listener) Addr() string
- Close · method · L78-L94 — func (l *Listener) Close() error
- ServeHTTP · method · L96-L105 — func (l *Listener) ServeHTTP(w http.ResponseWriter, r *http.Request)
- extractCallbackToken · function · L107-L122 — func extractCallbackToken(r *http.Request) string
- isCallbackToken · function · L124-L135 — func isCallbackToken(s string) bool
