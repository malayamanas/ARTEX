package server

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/intercept"
	"golang.org/x/crypto/bcrypt"
)

// The console lets only an administrator add tools, MCP servers and skills. An
// operator must not get the same change by approving an agent's request for it,
// directly, in a batch or through the ExecuteExtraTool wrapper.
func TestOperatorCannotApprovePersistentChange(t *testing.T) {
	s, adminLogin := sessionTestServer(t)
	d := s.m.pg
	if s.m.interceptor == nil {
		s.m.interceptor = intercept.New(d)
	}
	handler := s.Handler()
	admin := adminLogin()
	call := func(path, token, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec
	}

	const name, password = "persistence-operator", "example-original-1"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.ProvisionUser(t.Context(), db.NewUser{Username: name, Source: db.UserSourceLocal, PasswordHash: string(hash)}, db.RoleOperator, "", ""); err != nil {
		t.Fatal(err)
	}
	const scope = "persistence-role-test"
	t.Cleanup(func() {
		_, _ = d.Exec(`DELETE FROM intercept_pending WHERE task_id=$1`, scope)
		_, _ = d.Exec(`DELETE FROM users WHERE username=$1`, name)
	})
	rec := call("/api/auth/login", "", fmt.Sprintf(`{"username":%q,"password":%q}`, name, password))
	_, rest, _ := strings.Cut(rec.Body.String(), `"token":"`)
	operator, _, _ := strings.Cut(rest, `"`)
	if rec.Code != 200 || operator == "" {
		t.Fatalf("operator login = %d", rec.Code)
	}

	pending := func(tool, input string) int64 {
		t.Helper()
		id, err := d.CreateInterceptPending(0, 0, scope, "test", tool, []byte(input), "fixture")
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	status := func(id int64) string {
		t.Helper()
		p, err := d.GetInterceptPending(id)
		if err != nil || p == nil {
			t.Fatalf("pending %d: %v", id, err)
		}
		return p.Status
	}
	decide := func(id int64, token, decision string) int {
		t.Helper()
		return call(fmt.Sprintf("/api/intercept/pending/%d/decide", id), token, fmt.Sprintf(`{"decision":%q}`, decision)).Code
	}

	type request struct{ tool, input string }
	requests := []request{{"ExecuteExtraTool", `{"tool_name":"create_mcp","params":{}}`}}
	for _, tool := range intercept.PersistenceTools {
		requests = append(requests, request{tool, `{}`})
	}
	for _, q := range requests {
		id := pending(q.tool, q.input)
		if code := decide(id, operator, "allowed"); code != 403 || status(id) != "pending" {
			t.Errorf("%s %s: operator approval = %d, status %s; want 403 and still pending", q.tool, q.input, code, status(id))
		}
		batch := call("/api/intercept/pending/batch-decide", operator, fmt.Sprintf(`{"ids":[%d],"decision":"allowed"}`, id))
		if !strings.Contains(batch.Body.String(), `"decided":0`) || status(id) != "pending" {
			t.Errorf("%s: operator batch approval = %s, status %s", q.tool, batch.Body, status(id))
		}
	}

	// An operator may still refuse the change and approve an ordinary call.
	if id := pending("create_mcp", `{}`); decide(id, operator, "denied") != 200 || status(id) != "denied" {
		t.Errorf("operator denial: status %s, want denied", status(id))
	}
	if id := pending("Bash", `{"command":"ls"}`); decide(id, operator, "allowed") != 200 || status(id) != "allowed" {
		t.Errorf("operator approval of an ordinary call: status %s, want allowed", status(id))
	}
	if id := pending("create_mcp", `{}`); decide(id, admin, "allowed") != 200 || status(id) != "allowed" {
		t.Errorf("administrator approval: status %s, want allowed", status(id))
	}
}
