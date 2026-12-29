# db/task_templates.go

- TaskTemplate · struct · L28-L38 — TaskTemplate
- TaskTemplateInput · struct · L41-L47 — TaskTemplateInput
- TaskTemplatePatch · struct · L52-L60 — TaskTemplatePatch
- scanTaskTemplate · function · L64-L80 — func scanTaskTemplate(row interface{ Scan(...any) error }) (TaskTemplate, error)
- marshalTemplateRules · function · L84-L89 — func marshalTemplateRules(rules []TaskInterceptRuleInput) ([]byte, error)
- taskTemplateName · function · L92-L92 — func taskTemplateName(name string) string
- taskTemplateNKey · function · L95-L95 — func taskTemplateNKey(name string) string
- normalizeTaskTemplateInput · function · L97-L116 — func normalizeTaskTemplateInput(in TaskTemplateInput) (TaskTemplateInput, string, error)
- normalizeTaskTemplatePatch · function · L118-L156 — func normalizeTaskTemplatePatch(patch TaskTemplatePatch) (TaskTemplatePatch, *string, error)
- taskTemplateUniqueViolation · function · L158-L161 — func taskTemplateUniqueViolation(err error) bool
- taskTemplateCategoryViolation · function · L164-L167 — func taskTemplateCategoryViolation(err error) bool
- CreateTaskTemplate · method · L170-L194 — func (d *DB) CreateTaskTemplate(in TaskTemplateInput) (*TaskTemplate, error)
- ListTaskTemplates · method · L197-L212 — func (d *DB) ListTaskTemplates() ([]*TaskTemplate, error)
- GetTaskTemplate · method · L215-L224 — func (d *DB) GetTaskTemplate(id int64) (*TaskTemplate, error)
- UpdateTaskTemplate · method · L227-L235 — func (d *DB) UpdateTaskTemplate(id int64, in TaskTemplateInput) (*TaskTemplate, error)
- PatchTaskTemplate · method · L240-L278 — func (d *DB) PatchTaskTemplate(id int64, patch TaskTemplatePatch) (*TaskTemplate, error)
- DeleteTaskTemplate · method · L281-L288 — func (d *DB) DeleteTaskTemplate(id int64) (bool, error)
