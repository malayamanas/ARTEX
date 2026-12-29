# db/chat_bridge_approvals.go

- ChatBridgePush · struct · L17-L30 — ChatBridgePush
- ChatBridgeApprovalsToPush · method · L37-L78 — func (d *DB) ChatBridgeApprovalsToPush(ctx context.Context, kind string, allowedChats []string, groups bool, limit int) ([]ChatBridgePush, error)
- ChatBridgeApproval · struct · L81-L92 — ChatBridgeApproval
- CreateChatBridgeApproval · method · L97-L107 — func (d *DB) CreateChatBridgeApproval(ctx context.Context, kind, chatID string, pendingID int64, nonceHash, text string, expires time.Time) (id int64, created bool, err error)
- SetChatBridgeApprovalMessage · method · L110-L113 — func (d *DB) SetChatBridgeApprovalMessage(ctx context.Context, id int64, messageID string) error
- UseChatBridgeApproval · method · L122-L139 — func (d *DB) UseChatBridgeApproval(ctx context.Context, kind, chatID, messageID, nonceHash, by string, configVersion int64) (*ChatBridgeApproval, error)
- UseChatBridgeApprovalHashes · method · L145-L176 — func (d *DB) UseChatBridgeApprovalHashes(ctx context.Context, kind, chatID, messageID string, nonceHashes []string, by string, configVersion int64) (*ChatBridgeApproval, error)
- ChatBridgeApprovalsToClose · method · L181-L204 — func (d *DB) ChatBridgeApprovalsToClose(ctx context.Context, kind string, limit int) ([]ChatBridgeApproval, error)
- CloseChatBridgeApproval · method · L208-L215 — func (d *DB) CloseChatBridgeApproval(ctx context.Context, id int64, by string) (bool, error)
