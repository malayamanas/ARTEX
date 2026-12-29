# server/skill_usage.go

- meteredSkill · struct · L27-L33 — meteredSkill
- meterSkillTool · function · L36-L41 — func meterSkillTool(t actool.CoreTool, pg *db.DB, reg *skill.Registry, agentKey string, ri agent.RunInfo) actool.CoreTool
- Call · method · L43-L46 — func (m *meteredSkill) Call(ctx context.Context, input json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
- record · method · L50-L89 — func (m *meteredSkill) record(input json.RawMessage)
- cutLedgerSkillName · function · L91-L100 — func cutLedgerSkillName(name string) string
