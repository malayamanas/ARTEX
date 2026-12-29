# web/src/app/(main)/system/tools/page.tsx

- toRows · function · L44-L83 — function toRows(schema: Record<string, any>): ParamRow[]
- coerceDefault · function · L87-L96 — function coerceDefault(type: string, raw: string): unknown
- applyRows · function · L100-L128 — function applyRows(schema: Record<string, any>, rows: ParamRow[]): Record<string, any>
- ToolEditor · function · L131-L311 — function ToolEditor({ tool, agents, captureOn, ready, readErrors, onSaved, onClose, }: { tool: Tool; agents: Agent[]; captureOn: boolean; ready: boolean; readErrors: React.ReactNode; onSaved: () => void; onClose: () => void; })
- reset · function · L173-L182 — async function reset()
- ToolGridCard · function · L314-L363 — function ToolGridCard({ tool, onClick }: { tool: Tool; onClick: () => void })
- ToolsPage · function · L365-L567 — function ToolsPage()
- reload · function · L387-L387 — reload = ()
- CustomToolDialog · function · L571-L1004 — function CustomToolDialog({ edit, latest, agents, ready, readErrors, canDelete, onClose, onSaved, }: { edit: Tool | "new" | null; latest: Tool | undefined; agents: Agent[]; ready: boolean; readErrors: React.ReactNode; canDelete: boolean; onClose: () => void; onSaved: () => void; })
- buildExec · function · L611-L633 — function buildExec(): Record<string, unknown>
- save · function · L652-L692 — function save()
- del · function · L693-L702 — async function del()
- runTest · function · L714-L735 — function runTest()
