# db/chat_bridges.go

- ChatBridge · struct · L15-L32 — ChatBridge
- scanChatBridge · function · L39-L63 — func scanChatBridge(sc interface{ Scan(...any) error }) (*ChatBridge, error)
- ChatBridgeByKind · method · L66-L73 — func (d *DB) ChatBridgeByKind(ctx context.Context, kind string) (*ChatBridge, error)
- SaveChatBridge · method · L79-L110 — func (d *DB) SaveChatBridge(ctx context.Context, b *ChatBridge, resetOffset bool) (*ChatBridge, error)
- SetChatBridgeOffset · method · L117-L125 — func (d *DB) SetChatBridgeOffset(ctx context.Context, kind string, version, offset int64) (bool, error)
- ChatBridgeTask · method · L129-L139 — func (d *DB) ChatBridgeTask(ctx context.Context, kind, chatID string) (string, error)
- SetChatBridgeTask · method · L144-L148 — func (d *DB) SetChatBridgeTask(ctx context.Context, kind, chatID, chatType string, taskID int64) error
