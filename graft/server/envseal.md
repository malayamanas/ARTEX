# server/envseal.go

- SealProcessEnv · function · L42-L71 — func SealProcessEnv()
- restoreSealedEnv · function · L75-L97 — func restoreSealedEnv(raw string) error
- encodeSealedEnv · function · L102-L109 — func encodeSealedEnv(kvs []string) []byte
- decodeSealedEnv · function · L113-L129 — func decodeSealedEnv(b []byte) ([]string, error)
- isSecretName · function · L131-L133 — func isSecretName(name string) bool
- withoutSecretEnv · function · L136-L145 — func withoutSecretEnv(env []string) []string
