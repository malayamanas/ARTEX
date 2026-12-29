# server/chat_mentions.go

- chatMentionRef · struct · L26-L30 — chatMentionRef
- chatMentionInputError · struct · L32-L32 — chatMentionInputError
- Error · method · L34-L34 — func (e *chatMentionInputError) Error() string
- parseChatMentions · function · L36-L56 — func parseChatMentions(message string) ([]chatMentionRef, error)
- searchChatMentions · method · L58-L78 — func (s *Server) searchChatMentions(w http.ResponseWriter, r *http.Request)
- prepareChatMentionMessage · method · L83-L95 — func (s *Server) prepareChatMentionMessage(w http.ResponseWriter, message string) (string, bool)
- composeChatMentionMessage · function · L97-L137 — func composeChatMentionMessage(pg *db.DB, message string) (string, error)
- loadChatMention · function · L139-L180 — func loadChatMention(pg *db.DB, ref chatMentionRef) (any, error)
- boundChatMentionValue · function · L182-L202 — func boundChatMentionValue(value any) any
