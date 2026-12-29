# traffic/real_dir.go

- OpenRealDir · function · L10-L12 — func OpenRealDir(parent *os.Root, name string) (*os.Root, error)
- openRealDir · function · L16-L18 — func openRealDir(parent *os.Root, name, shown string) (*os.Root, error)
- openDataDir · function · L22-L24 — func openDataDir(dir string) (*os.Root, error)
- openCheckedRoot · function · L26-L48 — func openCheckedRoot(lstat func(string) (os.FileInfo, error), open func(string) (*os.Root, error), name, shown string) (*os.Root, error)
