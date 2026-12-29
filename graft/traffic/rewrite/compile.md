# traffic/rewrite/compile.go

- Options · struct · L10-L17 — Options
- Set · struct · L22-L27 — Set
- Compile · function · L31-L57 — func Compile(rules []Rule, opts Options) *Set
- Len · method · L60-L65 — func (s *Set) Len(phase Phase) int
- rules · method · L67-L72 — func (s *Set) rules(phase Phase) []*compiledRule
- LoadErrors · method · L76-L81 — func (s *Set) LoadErrors() map[int64]string
- NoteError · method · L85-L89 — func (s *Set) NoteError(id int64, class string)
- LastError · struct · L93-L97 — LastError
- ErrorLog · struct · L101-L104 — ErrorLog
- record · method · L106-L116 — func (l *ErrorLog) record(id int64, class string)
- Get · method · L119-L124 — func (l *ErrorLog) Get(id int64) (LastError, bool)
- Forget · method · L127-L131 — func (l *ErrorLog) Forget(id int64)
