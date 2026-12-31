package server

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/Autumn-27/artex/chatbridge"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/intercept"
)

// A chat user has no PurpleSpider role, so chat never approves a request that
// stores a tool, MCP server or skill: the push offers only Block, and an Allow
// button sent before that rule existed leaves the request for an administrator.
func TestChatBridgeCannotApprovePersistentChange(t *testing.T) {
	s, task, fake := bridgeCommandServer(t)
	ctx := context.Background()
	pg := s.m.PG()
	tid, _ := strconv.ParseInt(task.ID, 10, 64)
	if _, err := pg.SaveChatBridge(ctx, &db.ChatBridge{
		Kind: fakeBridgeKind, Enabled: true, Config: json.RawMessage(`{"bot_token":"x"}`),
		AllowedChats: []string{"-100"}, AllowedUsers: []string{"7"}, ShareText: true,
	}, false); err != nil {
		t.Fatal(err)
	}
	if err := pg.SetChatBridgeTask(ctx, fakeBridgeKind, "-100", "supergroup", tid); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pg.Exec(`DELETE FROM intercept_pending WHERE task_id=$1`, task.ID) })
	push := func(tool, input string) (int64, []chatbridge.Button, string) {
		t.Helper()
		id, err := pg.CreateInterceptPending(0, 0, task.ID, "worker-1", tool, []byte(input), "rule says ask")
		if err != nil {
			t.Fatal(err)
		}
		before := len(fake.buttons)
		s.chatBridgeApprovalTick(ctx, fakeBridgeKind)
		if len(fake.buttons) != before+1 {
			t.Fatalf("%s: pushes = %d, want one more than %d", tool, len(fake.buttons), before)
		}
		msg := fake.buttons[before]
		return id, msg.rows[0], msg.messageID
	}
	press := func(data, messageID string) {
		s.bridgeApprovalPress(ctx, chatbridge.Request{
			Kind: fakeBridgeKind, ChatID: "-100", ChatType: "supergroup", UserID: "7", Args: data, MessageID: messageID,
		})
	}
	status := func(id int64) string {
		t.Helper()
		p, err := pg.GetInterceptPending(id)
		if err != nil || p == nil {
			t.Fatalf("pending %d: %v", id, err)
		}
		return p.Status
	}

	type request struct{ tool, input string }
	requests := []request{{"ExecuteExtraTool", `{"tool_name":"create_mcp","params":{}}`}}
	for _, tool := range intercept.PersistenceTools {
		requests = append(requests, request{tool, `{}`})
	}
	for _, q := range requests {
		id, row, messageID := push(q.tool, q.input)
		if len(row) != 1 || row[0].Text != "Block" {
			t.Errorf("%s: buttons = %+v, want only Block", q.tool, row)
		}
		press(row[len(row)-1].Data, messageID)
		if got := status(id); got != "denied" {
			t.Errorf("%s: status after Block = %s, want denied", q.tool, got)
		}

		// A push that carries a working Allow button, as an earlier release sent.
		id, row, messageID = push("bash", `{"command":"id"}`)
		if len(row) != 2 {
			t.Fatalf("ordinary call buttons = %+v, want Allow and Block", row)
		}
		if _, err := pg.Exec(`UPDATE intercept_pending SET tool_name=$2, tool_input=$3 WHERE id=$1`, id, q.tool, q.input); err != nil {
			t.Fatal(err)
		}
		press(row[0].Data, messageID)
		if got := status(id); got != "pending" {
			t.Errorf("%s: status after an old Allow button = %s, want pending", q.tool, got)
		}
	}
}
