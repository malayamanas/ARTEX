# traffic/blob.go

- stagedBlob · struct · L13-L16 — stagedBlob
- stagingDir · function · L18-L18 — func stagingDir(dir string) string
- resetStaging · function · L22-L27 — func resetStaging(dir string) error
- stageBlob · method · L31-L51 — func (t *Traffic) stageBlob(body []byte) *stagedBlob
- place · method · L56-L65 — func (s *stagedBlob) place(path string) bool
- discard · method · L68-L72 — func (s *stagedBlob) discard()
