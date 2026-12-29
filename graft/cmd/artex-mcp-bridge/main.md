# cmd/artex-mcp-bridge/main.go

- main · function · L26-L43 — func main()
- decode · function · L45-L51 — func decode(encoded string, out any) error
- call · function · L53-L94 — func call(encoded string) error
- serve · function · L96-L133 — func serve(name, encoded string) error
- bridgeHandler · function · L135-L196 — func bridgeHandler(name string, descriptors []sandbox.MCPTool, lookup map[string]actool.CoreTool, probe func(context.Context) error) http.Handler
