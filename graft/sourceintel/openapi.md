# sourceintel/openapi.go

- isOpenAPISpecFile · function · L25-L36 — func isOpenAPISpecFile(name string) bool
- openapiScan · struct · L56-L60 — openapiScan
- spend · method · L62-L69 — func (s *openapiScan) spend() bool
- resolve · method · L74-L87 — func (s *openapiScan) resolve(n *yaml.Node) *yaml.Node
- openapiRoutes · function · L89-L136 — func openapiRoutes(content []byte) []SourceRoute
- authHint · method · L141-L160 — func (s *openapiScan) authHint(op *yaml.Node, global string) string
- yamlKV · struct · L163-L163 — yamlKV
- mapEntries · method · L169-L173 — func (s *openapiScan) mapEntries(m *yaml.Node) []yamlKV
- collectEntries · method · L175-L218 — func (s *openapiScan) collectEntries(m *yaml.Node, seen map[string]bool, out *[]yamlKV, visited map[*yaml.Node]bool, depth int)
- securityMaybe · method · L222-L227 — func (s *openapiScan) securityMaybe(sec *yaml.Node) string
- securityState · method · L234-L255 — func (s *openapiScan) securityState(sec *yaml.Node) string
- mapValue · method · L261-L263 — func (s *openapiScan) mapValue(m *yaml.Node, key string) *yaml.Node
- mapValueRec · method · L265-L310 — func (s *openapiScan) mapValueRec(m *yaml.Node, key string, visited map[*yaml.Node]bool, depth int) *yaml.Node
