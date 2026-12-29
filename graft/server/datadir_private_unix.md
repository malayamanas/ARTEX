# server/datadir_private_unix.go

- LockDownPrivateDataDirs · function · L41-L72 — func LockDownPrivateDataDirs(dataDir string) error
- lockDownPrivateTree · function · L76-L121 — func lockDownPrivateTree(dir *os.Root, shown string) error
- lockDownPrivateFile · function · L125-L150 — func lockDownPrivateFile(dir *os.Root, name, shown string, want os.FileInfo) error
- privateSingleLinkFile · function · L154-L162 — func privateSingleLinkFile(shown string, fi os.FileInfo) error
- narrowMode · function · L165-L175 — func narrowMode(f *os.File, allowed os.FileMode) error
