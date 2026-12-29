# internal/vedascatalog/catalog.go

- Entry · struct · L28-L38 — Entry
- Page · struct · L40-L44 — Page
- Read · function · L48-L118 — func Read(base, revision, query string, offset, limit int) (Page, error)
- openRegular · function · L120-L142 — func openRegular(root *os.Root, path string) (*os.File, error)
- readFile · function · L144-L155 — func readFile(root *os.Root, path string, limit int64) ([]byte, error)
- inspect · function · L157-L199 — func inspect(root *os.Root, revision, path, digest string) Entry
- validYAML · function · L201-L222 — func validYAML(node *yaml.Node, depth int, count *int) bool
- child · function · L224-L233 — func child(node *yaml.Node, key string) *yaml.Node
- field · function · L235-L240 — func field(node *yaml.Node, key string) string
