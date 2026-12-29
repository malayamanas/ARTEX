# db/chat_mentions.go

- ChatMention · struct · L12-L17 — ChatMention
- ChatMentionPage · struct · L19-L22 — ChatMentionPage
- chatMentionCursor · struct · L26-L32 — chatMentionCursor
- ValidChatMentionKind · function · L34-L40 — func ValidChatMentionKind(kind string) bool
- SearchChatMentions · method · L44-L47 — func (d *DB) SearchChatMentions(ctx context.Context, kind, query string) ([]ChatMention, error)
- SearchChatMentionsPage · method · L51-L112 — func (d *DB) SearchChatMentionsPage(ctx context.Context, kind, query, cursor string) (ChatMentionPage, error)
