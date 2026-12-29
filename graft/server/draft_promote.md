# server/draft_promote.go

- stagedUploadDir · function · L26-L29 — func stagedUploadDir(workDir string) *regexp.Regexp
- promoteStagedUploads · method · L57-L184 — func (s *Server) promoteStagedUploads(taskID int64, description string) (string, error)
- stagedRef · struct · L74-L78 — stagedRef
- stagedUploadNames · function · L189-L214 — func stagedUploadNames(root *os.Root, staged string) ([]string, error)
- stagedUploadFailure · function · L217-L239 — func stagedUploadFailure(root *os.Root, staged string) string
- workerUploadPath · function · L246-L251 — func workerUploadPath(destDir, name string) string
- copyStagedUpload · function · L257-L285 — func copyStagedUpload(root *os.Root, relSrc, dest string) error
- promoteTaskUploads · method · L290-L305 — func (s *Server) promoteTaskUploads(taskID int64, description string) string
- isReferenceSpace · function · L308-L314 — func isReferenceSpace(b byte) bool
- referenceEnds · function · L320-L331 — func referenceEnds(s string, i int) bool
