# web/src/components/task-template-controls.tsx

- TaskTemplateDrafts · type · L50-L53 — type TaskTemplateDrafts = { newDraft: TemplateDraft | null; seedDraft: { key: string; draft: TemplateDraft } | null; };
- TaskTemplateManagerProps · interface · L55-L64 — interface TaskTemplateManagerProps
- TaskTemplateManager · function · L66-L364 — function TaskTemplateManager({ drafts, open, onOpenChange, templates, seed, onCreated, onUpdated, onDeleted, }: TaskTemplateManagerProps)
- stashDraft · function · L106-L120 — stashDraft = ()
- changeOpen · function · L121-L124 — changeOpen = (next: boolean)
- selectTemplate · function · L126-L130 — selectTemplate = (template: TaskTemplate)
- startNew · function · L132-L137 — startNew = ()
- save · function · L139-L179 — async function save()
- remove · function · L181-L195 — async function remove()
- TaskTemplateControlsProps · interface · L366-L376 — interface TaskTemplateControlsProps
- TaskTemplateControls · function · L378-L561 — function TaskTemplateControls({ drafts, description, goal, categoryID, interceptRules, selectedTemplateID, onSelectedTemplateIDChange, onApply, portalContainer, }: TaskTemplateControlsProps)
- applyTemplate · function · L419-L423 — applyTemplate = (template: TaskTemplate)
- chooseTemplate · function · L425-L439 — chooseTemplate = (template: TaskTemplate | null)
- deleteTemplate · function · L441-L444 — deleteTemplate = (id: number)
