# agent/tool_availability.go

- toolAvailabilityEntry · struct · L61-L64 — toolAvailabilityEntry
- toolAvailabilityBlock · function · L82-L106 — func toolAvailabilityBlock(ctx context.Context) string
- cacheSandboxToolAvailability · function · L110-L128 — func cacheSandboxToolAvailability(taskID, block string)
- localToolAvailability · function · L130-L138 — func localToolAvailability() string
- probeSandboxTools · function · L140-L167 — func probeSandboxTools(ctx context.Context) (map[string]bool, error)
- toolAvailabilityProbeCommand · function · L169-L171 — func toolAvailabilityProbeCommand() string
- probeTools · function · L174-L182 — func probeTools(lookPath func(string) (string, error)) map[string]bool
- renderToolAvailability · function · L186-L218 — func renderToolAvailability(present map[string]bool) string
