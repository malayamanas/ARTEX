# server/task_scope_company_filter_test.go

- taskCompanyFilterFixture · struct · L21-L24 — taskCompanyFilterFixture
- newTaskCompanyFilterFixture · function · L26-L34 — func newTaskCompanyFilterFixture(t *testing.T) *taskCompanyFilterFixture
- liveTask · method · L36-L44 — func (f *taskCompanyFilterFixture) liveTask(opts db.TaskCreateOptions) *Task
- addCompany · method · L46-L56 — func (f *taskCompanyFilterFixture) addCompany(task *Task, companyID int64)
- removeCompany · method · L58-L80 — func (f *taskCompanyFilterFixture) removeCompany(task *Task, companyID int64)
- listed · method · L82-L96 — func (f *taskCompanyFilterFixture) listed(task *Task, companyID int64) bool
- wantCompanies · method · L100-L123 — func (f *taskCompanyFilterFixture) wantCompanies(step string, task *Task, want ...int64)
- TestTaskCompanyScopeEditsRefreshListFilter · function · L125-L141 — func TestTaskCompanyScopeEditsRefreshListFilter(t *testing.T)
- TestTaskCompanyScopeEditKeepsAgentLinkedCompanyListed · function · L146-L159 — func TestTaskCompanyScopeEditKeepsAgentLinkedCompanyListed(t *testing.T)
