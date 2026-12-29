# landlock/landlock_linux.go

- ABI · function · L16-L22 — func ABI() int
- rights · struct · L28-L34 — rights
- rightsFor · function · L36-L67 — func rightsFor(abi int) rights
- ruleRights · function · L72-L94 — func ruleRights(access Access, isDir, isRegular bool, r rights) uint64
- Restrict · function · L103-L112 — func Restrict(p Policy) error
- restrict · function · L114-L184 — func restrict(abi int, p Policy) error
