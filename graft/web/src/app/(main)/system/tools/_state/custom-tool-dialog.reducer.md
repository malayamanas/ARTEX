# web/src/app/(main)/system/tools/_state/custom-tool-dialog.reducer.ts

- CustomToolKind · type · L4-L4 — type CustomToolKind = "shell" | "command" | "script" | "http";
- ExecState · type · L6-L16 — type ExecState = { command: string; code: string; method: string; url: string; headers: string; body: string; timeout_ms: string; proxy: string; use_recording_proxy: boolean; };
- CustomToolForm · type · L18-L27 — type CustomToolForm = { key: string; description: string; kind: CustomToolKind; ex: ExecState; schemaText: string; bound: string[]; deferred: boolean; enabled: boolean; };
- CustomToolTestResult · type · L29-L29 — type CustomToolTestResult = { output: string; is_error: boolean };
- CustomToolTest · type · L31-L34 — type CustomToolTest = { paramsText: string; result: CustomToolTestResult | null; };
- CustomToolDialogState · type · L36-L41 — type CustomToolDialogState = { form: CustomToolForm; /** Server values the form was last filled from; fields that differ are unsaved edits. */ base: CustomToolForm; test: CustomToolTest; };
- CustomToolDialogAction · type · L43-L50 — type CustomToolDialogAction = | { type: "editLoaded"; edit: Tool | "new" } /** The open tool was read again: unsaved edits stay, the rest is updated; what it runs and who may run it move as one unit. */ | { type: "toolRefreshed"; tool: Tool } | { type: "formFieldChanged"; patch: Partial<Omit<CustomToolForm, "ex">> } | { type: "execFieldChanged"; patch: Partial<ExecState> } | { type: "agentToggled"; agent: string } | { type: "testChanged"; patch: Partial<CustomToolTest> };
- formFromTool · function · L81-L105 — function formFromTool(tool: Tool): CustomToolForm
- behaviorOf · function · L107-L109 — function behaviorOf({ kind, ex, schemaText, bound, enabled }: CustomToolForm)
- customToolDialogReducer · function · L111-L137 — function customToolDialogReducer( state: CustomToolDialogState, action: CustomToolDialogAction, ): CustomToolDialogState
