# agent/capability.go

- SetCapabilityStrictMode · function · L20-L26 — func SetCapabilityStrictMode(strict bool)
- ResetCapabilityStrictMode · function · L29-L31 — func ResetCapabilityStrictMode()
- capabilityStrictEnabled · function · L33-L42 — func capabilityStrictEnabled() bool
- capabilityPayload · struct · L44-L57 — capabilityPayload
- isCapabilityNode · function · L59-L71 — func isCapabilityNode(n *db.Node) (capabilityPayload, bool)
- recordCapability · method · L73-L202 — func (t *ToolSet) recordCapability() actool.CoreTool
- checkIntentCapabilities · method · L204-L237 — func (t *ToolSet) checkIntentCapabilities(it intentItem) (warning string, err error)
- capabilityOverview · method · L239-L273 — func (t *ToolSet) capabilityOverview() (held, required, closed []map[string]any)
- newestLedger · function · L281-L286 — func newestLedger(list []map[string]any) ([]map[string]any, int)
- putLedger · function · L290-L299 — func putLedger(out map[string]any, key string, list []map[string]any)
- withOlderCapabilities · method · L304-L318 — func (t *ToolSet) withOlderCapabilities(window []*db.Node) []*db.Node
- mergeCapabilityProofs · method · L323-L391 — func (t *ToolSet) mergeCapabilityProofs(ref *capRef, provingIDs []int64, trafficRefs []string) (bool, error)
- findDuplicateHeldCapability · function · L397-L430 — func findDuplicateHeldCapability(nodes []*db.Node, candidate capabilityPayload, provingIDs []int64, verified bool) (capRef, bool)
