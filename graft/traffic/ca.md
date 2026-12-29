# traffic/ca.go

- loadCA · function · L43-L82 — func loadCA(dir string) (cert.CA, error)
- createFile · function · L87-L106 — func createFile(ca *os.Root, name string, data []byte, perm os.FileMode) error
- newCAFile · function · L110-L148 — func newCAFile() ([]byte, error)
- parseCA · function · L152-L175 — func parseCA(data []byte) (*cert.SelfSignCA, error)
- mitmCA · struct · L184-L188 — mitmCA
- GetRootCA · method · L190-L190 — func (m *mitmCA) GetRootCA() *x509.Certificate
- GetCert · method · L192-L210 — func (m *mitmCA) GetCert(host string) (*tls.Certificate, error)
