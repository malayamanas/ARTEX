# traffic/rewrite/rule_test.go

- rule · function · L12-L14 — func rule(id int64, phase Phase, priority int, m Matchers, actions ...Action) Rule
- compile · function · L17-L24 — func compile(t *testing.T, opts Options, rules ...Rule) *Set
- request · function · L26-L35 — func request(method, rawURL string, header http.Header, body string) Request
- setHeader · function · L37-L39 — func setHeader(name, value string) Action
- TestValidateAcceptsEveryAction · function · L41-L64 — func TestValidateAcceptsEveryAction(t *testing.T)
- TestValidateForbidden · function · L67-L123 — func TestValidateForbidden(t *testing.T)
- TestValidateHostGlob · function · L125-L145 — func TestValidateHostGlob(t *testing.T)
- TestValidateErrorOmitsValue · function · L148-L166 — func TestValidateErrorOmitsValue(t *testing.T)
- TestCompileLoadError · function · L168-L191 — func TestCompileLoadError(t *testing.T)
- TestErrorLog · function · L193-L210 — func TestErrorLog(t *testing.T)
