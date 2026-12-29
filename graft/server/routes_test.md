# server/routes_test.go

- TestEveryRouteHasPermission · function · L34-L72 — func TestEveryRouteHasPermission(t *testing.T)
- TestNoRawRouteRegistration · function · L79-L116 — func TestNoRawRouteRegistration(t *testing.T)
- rootRouteAllowed · function · L120-L133 — func rootRouteAllowed(method string, call *ast.CallExpr) bool
- TestHandlerDeniesAuthenticatedRoutesWithoutSession · function · L137-L152 — func TestHandlerDeniesAuthenticatedRoutesWithoutSession(t *testing.T)
- TestUntaggedRouteIsForbidden · function · L159-L227 — func TestUntaggedRouteIsForbidden(t *testing.T)
- TestHandleWithoutPermissionPanics · function · L229-L236 — func TestHandleWithoutPermissionPanics(t *testing.T)
