# db/task_categories.go

- TaskCategory · struct · L28-L35 — TaskCategory
- scanTaskCategory · function · L41-L45 — func scanTaskCategory(row interface{ Scan(...any) error }) (TaskCategory, error)
- normalizeTaskCategoryName · function · L47-L56 — func normalizeTaskCategoryName(name string) (string, string, error)
- taskCategoryUniqueViolation · function · L58-L61 — func taskCategoryUniqueViolation(err error) bool
- CreateTaskCategory · method · L63-L84 — func (d *DB) CreateTaskCategory(name string) (*TaskCategory, error)
- ListTaskCategories · method · L86-L106 — func (d *DB) ListTaskCategories() ([]*TaskCategory, error)
- GetTaskCategory · method · L108-L122 — func (d *DB) GetTaskCategory(id int64) (*TaskCategory, error)
- RenameTaskCategory · method · L124-L147 — func (d *DB) RenameTaskCategory(id int64, name string) (*TaskCategory, error)
- DeleteTaskCategory · method · L151-L158 — func (d *DB) DeleteTaskCategory(id int64) (bool, error)
- SetTaskCategory · method · L161-L205 — func (d *DB) SetTaskCategory(taskID int64, categoryID *int64) (*TaskCategory, error)
- SetTasksCategory · method · L212-L282 — func (d *DB) SetTasksCategory(taskIDs []int64, categoryID *int64) ([]int64, *TaskCategory, error)
