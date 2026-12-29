# traffic/cakey_unix.go

- RestrictCAKey · function · L41-L52 — func RestrictCAKey(root *os.Root, dirs ...string) error
- restrictFile · function · L56-L95 — func restrictFile(r *os.Root, file, shown string, perm os.FileMode) error
- replaceFile · function · L101-L134 — func replaceFile(r *os.Root, file string, f *os.File, fi os.FileInfo, perm os.FileMode) (err error)
- singleLinkRegular · function · L138-L150 — func singleLinkRegular(name string, fi os.FileInfo) error
- RestrictFile · function · L156-L158 — func RestrictFile(root *os.Root, name string, perm os.FileMode) error
- checkCATree · function · L167-L197 — func checkCATree(dir string) error
- openCADir · function · L204-L211 — func openCADir(dir string) (*os.Root, error)
- readCAKey · function · L217-L238 — func readCAKey(ca *os.Root) ([]byte, error)
- restrictCAKey · function · L241-L248 — func restrictCAKey(dir string) error
