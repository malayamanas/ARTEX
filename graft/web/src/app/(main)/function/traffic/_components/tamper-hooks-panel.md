# web/src/app/(main)/function/traffic/_components/tamper-hooks-panel.tsx

- emptyEditor · function · L74-L92 — function emptyEditor(phase: TamperHookPhase = "request"): EditorState
- editorFromHook · function · L94-L113 — function editorFromHook(h: TamperHook): EditorState
- TamperHooksPanel · function · L115-L1190 — function TamperHooksPanel({ recentExchanges = [] }: { recentExchanges?: TrafficExchange[] })
- handleToggle · function · L138-L151 — handleToggle = async (hook: TamperHook, next: boolean)
- handleSave · function · L153-L186 — handleSave = async ()
- handleDelete · function · L188-L201 — handleDelete = async ()
- openVersions · function · L203-L213 — openVersions = async (hook: TamperHook)
- handleRollback · function · L215-L232 — handleRollback = async ()
- openDryRunForDraft · function · L234-L248 — openDryRunForDraft = ()
- loadExchangeIntoDryRun · function · L250-L284 — loadExchangeIntoDryRun = async (id: string)
- runDryRun · function · L286-L320 — runDryRun = async ()
