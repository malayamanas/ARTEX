# web/src/app/(main)/system/skills/_state/skills-page.reducer.ts

- Selected · type · L5-L5 — type Selected = { skill: string; path: null } | { skill: string; path: string };
- Creating · type · L7-L11 — type Creating = { skill: string; inDir: string; kind: "file" | "dir"; } | null;
- PendingDelete · type · L13-L17 — type PendingDelete = | { kind: "skill"; skill: string } | { kind: "file"; skill: string; path: string } | { kind: "dir"; skill: string; path: string } | null;
- SkillFileEditor · type · L19-L22 — type SkillFileEditor = { content: string; dirty: boolean; };
- InlineCreate · type · L24-L27 — type InlineCreate = { creating: Creating; name: string; };
- NewSkillForm · type · L29-L38 — type NewSkillForm = { name: string; desc: string; license: string; compat: string; inst: string; mcps: string[]; /** Agent ids granted visibility once the skill is created. */ visibility: string[]; };
- NewSkillDialog · type · L40-L43 — type NewSkillDialog = { open: boolean; form: NewSkillForm; };
- SkillsPageState · type · L45-L55 — type SkillsPageState = { /** Expanded tree nodes: skill names and `${skill}:${dirPath}` keys. */ expanded: Set<string>; selected: Selected | null; editor: SkillFileEditor; inlineCreate: InlineCreate; newSkill: NewSkillDialog; /** MCPs linked to the selected skill (optimistic, rolled back on error). */ detailMcps: string[]; pendingDelete: PendingDelete; };
- SkillsPageAction · type · L57-L78 — type SkillsPageAction = | { type: "nodeToggled"; key: string } /** Expands a skill and every folder along `dirPath`. */ | { type: "pathExpanded"; skill: string; dirPath: string } /** Always stores a new object, so selecting the same file again reloads it. */ | { type: "selected"; selected: Selected | null } | { type: "skillDeleted"; skill: string } | { type: "pathDeleted"; skill: string; path: string } | { type: "fileCleared" } | { type: "fileLoaded"; content: string } | { type: "fileEdited"; content: string } | { type: "fileSaved" } | { type: "inlineCreateStarted"; skill: string; inDir: string; kind: "file" | "dir" } | { type: "inlineCreateNameChanged"; name: string } | { type: "inlineCreateEnded" } | { type: "newSkillOpenChanged"; open: boolean } | { type: "newSkillFieldChanged"; patch: Partial<NewSkillForm> } | { type: "newSkillMcpToggled"; name: string; on: boolean } | { type: "newSkillAgentToggled"; id: string; on: boolean } | { type: "newSkillCreated" } | { type: "detailMcpsSet"; mcps: string[] } | { type: "pendingDeleteChanged"; pendingDelete: PendingDelete };
- setEditor · function · L100-L102 — function setEditor(state: SkillsPageState, patch: Partial<SkillFileEditor>): SkillsPageState
- setNewSkillForm · function · L104-L107 — function setNewSkillForm(state: SkillsPageState, patch: Partial<NewSkillForm>): SkillsPageState
- toggleIn · function · L109-L111 — function toggleIn<T>(list: T[], item: T, on: boolean): T[]
- expandPath · function · L113-L124 — function expandPath(expanded: Set<string>, skill: string, dirPath: string): Set<string>
- skillsPageReducer · function · L126-L177 — function skillsPageReducer(state: SkillsPageState, action: SkillsPageAction): SkillsPageState
