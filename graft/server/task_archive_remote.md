# server/task_archive_remote.go

- remoteArchiveJournal · struct · L18-L23 — remoteArchiveJournal
- validateStoredArchive · method · L25-L30 — func (s *Server) validateStoredArchive(uri string) error
- removeLocalArchivePackage · function · L32-L37 — func removeLocalArchivePackage(filename string) error
- removeStoredArchive · method · L39-L47 — func (s *Server) removeStoredArchive(uri string) error
- writeRemoteArchiveJournal · method · L49-L75 — func (s *Server) writeRemoteArchiveJournal(j remoteArchiveJournal) (string, error)
- recoverRemoteArchiveJournals · method · L77-L97 — func (s *Server) recoverRemoteArchiveJournals() error
- recoverRemoteArchiveJournal · method · L99-L151 — func (s *Server) recoverRemoteArchiveJournal(name string) error
- deleteRemoteTaskArchive · method · L153-L168 — func (s *Server) deleteRemoteTaskArchive(job *pgdb.TaskArchive) error
