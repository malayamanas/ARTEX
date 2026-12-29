# agent/py_exec_unix.go

- startPyProc · function · L17-L52 — func startPyProc(python []string, cwd string, env []string, out *os.File) (*pyProc, error)
- send · method · L55-L58 — func (p *pyProc) send(line []byte, out *os.File)
- killGroup · function · L61-L63 — func killGroup(pid int)
