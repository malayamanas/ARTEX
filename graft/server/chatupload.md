# server/chatupload.go

- chatAttachment · struct · L46-L53 — chatAttachment
- chatUpload · method · L67-L170 — func (s *Server) chatUpload(w http.ResponseWriter, r *http.Request)
- composeAgentMessage · function · L176-L187 — func composeAgentMessage(msg string, atts []chatAttachment, baseDir string) string
- userActivityWithAttachments · function · L192-L199 — func userActivityWithAttachments(worker, text string, atts []chatAttachment) db.Activity
- humanBytes · function · L201-L210 — func humanBytes(n int64) string
- ensureRootRealDir · function · L215-L225 — func ensureRootRealDir(root *os.Root, relDir string, perm os.FileMode) error
- saveRootChatUpload · function · L232-L287 — func saveRootChatUpload(root *os.Root, relDir, name string, hdr *multipart.FileHeader) (string, error)
- uniqueRootUploadPath · function · L289-L309 — func uniqueRootUploadPath(root *os.Root, relDir, name string) (relPath, finalName string, err error)
- rootUploadPathFree · function · L311-L320 — func rootUploadPathFree(root *os.Root, relPath string) (bool, error)
