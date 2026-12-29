# intercept/argv.go

- argvPrefixLen · function · L30-L43 — func argvPrefixLen(tokens []string) int
- ArgvPrefixOf · function · L46-L46 — func ArgvPrefixOf(tokens []string) []string
- argvWord · struct · L51-L56 — argvWord
- ParseSimpleCommand · function · L78-L128 — func ParseSimpleCommand(command string) ([]argvWord, error)
- argvWordOf · function · L131-L167 — func argvWordOf(w *syntax.Word) (argvWord, bool)
- ArgvPrefix · function · L174-L196 — func ArgvPrefix(command string) ([]string, error)
- checkArgvToken · function · L202-L213 — func checkArgvToken(tok string) error
- ParseArgvPattern · function · L218-L232 — func ParseArgvPattern(pattern string) ([]string, error)
- argvRuleMatches · function · L236-L256 — func argvRuleMatches(tokens []string, toolName string, input []byte) bool
