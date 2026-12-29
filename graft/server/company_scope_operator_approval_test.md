# server/company_scope_operator_approval_test.go

- companyEgressFixture · struct · L23-L29 — companyEgressFixture
- newCompanyEgressFixture · function · L31-L39 — func newCompanyEgressFixture(t *testing.T) *companyEgressFixture
- operatorCreateCompany · method · L41-L57 — func (f *companyEgressFixture) operatorCreateCompany(name string, scope []map[string]string) int64
- operatorAddScope · method · L59-L69 — func (f *companyEgressFixture) operatorAddScope(companyID int64, scope []map[string]string)
- agentTool · method · L72-L96 — func (f *companyEgressFixture) agentTool(role, name string, taskID int64, input any) string
- operatorApproveCompany · method · L98-L103 — func (f *companyEgressFixture) operatorApproveCompany(taskID, companyID int64)
- newTask · method · L105-L113 — func (f *companyEgressFixture) newTask(name string, companyIDs ...int64) int64
- egress · method · L117-L129 — func (f *companyEgressFixture) egress(taskID, companyID int64) (frozen, proxy []string)
- egressHasAny · function · L131-L140 — func egressHasAny(list []string, values ...string) string
- TestAgentCompanyScopeNotPromotedOnOperatorReapproval · function · L144-L178 — func TestAgentCompanyScopeNotPromotedOnOperatorReapproval(t *testing.T)
- TestOperatorCompanyScopePromotedOnApproval · function · L182-L208 — func TestOperatorCompanyScopePromotedOnApproval(t *testing.T)
- TestInsertAssetsHostsNotPromotedOnOperatorSelection · function · L213-L277 — func TestInsertAssetsHostsNotPromotedOnOperatorSelection(t *testing.T)
- TestOperatorCompanyRevocationDropsEgress · function · L280-L310 — func TestOperatorCompanyRevocationDropsEgress(t *testing.T)
