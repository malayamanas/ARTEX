# agent/wrapup.go

- SetWrapupOverride · function · L31-L35 — func SetWrapupOverride(f func(agentKey string) (string, bool))
- WrapupOverride · function · L38-L42 — func WrapupOverride() func(agentKey string) (string, bool)
- SetWrapupMaxTurnsOverride · function · L50-L54 — func SetWrapupMaxTurnsOverride(f func(agentKey string) (int, bool))
- WrapupMaxTurnsOverride · function · L57-L61 — func WrapupMaxTurnsOverride() func(agentKey string) (int, bool)
- WrapupDefault · function · L92-L97 — func WrapupDefault(agentKey string) string
- WrapupTurnsDefault · function · L101-L106 — func WrapupTurnsDefault(agentKey string) int
- resolveWrapup · function · L110-L117 — func resolveWrapup(agentKey string) string
- resolveWrapupTurns · function · L121-L128 — func resolveWrapupTurns(agentKey string) int
- wrapupSettlement · function · L134-L140 — func wrapupSettlement(agentKey string, disabledTools []string) *harness.Settlement
- SetWrapupTaskTimeoutOverride · function · L160-L164 — func SetWrapupTaskTimeoutOverride(f func(agentKey string) (string, bool))
- WrapupTaskTimeoutOverride · function · L167-L171 — func WrapupTaskTimeoutOverride() func(agentKey string) (string, bool)
- SetWrapupTaskTimeoutTurnsOverride · function · L174-L178 — func SetWrapupTaskTimeoutTurnsOverride(f func(agentKey string) (int, bool))
- WrapupTaskTimeoutTurnsOverride · function · L181-L185 — func WrapupTaskTimeoutTurnsOverride() func(agentKey string) (int, bool)
- TaskTimeoutWrapupDefault · function · L198-L200 — func TaskTimeoutWrapupDefault(agentKey string) string
- resolveTaskTimeoutWrapup · function · L205-L212 — func resolveTaskTimeoutWrapup(agentKey string) string
- resolveTaskTimeoutTurns · function · L214-L221 — func resolveTaskTimeoutTurns(agentKey string) int
- wrapupSettlementForTask · function · L234-L251 — func wrapupSettlementForTask(agentKey string, disabledTools []string, clamped bool) *harness.Settlement
