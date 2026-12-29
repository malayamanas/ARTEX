# traffic/transparent.go

- TransparentTCPConfig · struct · L51-L77 — TransparentTCPConfig
- TransparentTCPConfigFromEnv · function · L81-L102 — func TransparentTCPConfigFromEnv() (TransparentTCPConfig, bool)
- withDefaults · method · L104-L137 — func (c TransparentTCPConfig) withDefaults() TransparentTCPConfig
- parseOriginalDstIPv4 · function · L147-L167 — func parseOriginalDstIPv4(raw []byte) (net.IP, int, error)
- isSelfRedirect · function · L172-L184 — func isSelfRedirect(origIP net.IP, origPort int, localAddr net.Addr) bool
- transparentServer · struct · L186-L198 — transparentServer
- StartTransparentTCP · method · L203-L240 — func (t *Traffic) StartTransparentTCP(cfg TransparentTCPConfig) (string, error)
- TransparentTCPAddr · method · L244-L251 — func (t *Traffic) TransparentTCPAddr() string
- Close · method · L253-L266 — func (s *transparentServer) Close() error
- stopping · method · L268-L275 — func (s *transparentServer) stopping() bool
- trackConn · method · L277-L285 — func (s *transparentServer) trackConn(c net.Conn) bool
- untrackConn · method · L287-L291 — func (s *transparentServer) untrackConn(c net.Conn)
- serve · method · L293-L320 — func (s *transparentServer) serve()
- handleConn · method · L322-L370 — func (s *transparentServer) handleConn(client net.Conn)
- recoverOriginalDst · method · L372-L405 — func (s *transparentServer) recoverOriginalDst(client net.Conn) (net.IP, int, error)
- res · struct · L373-L377 — res
- dialTarget · method · L407-L435 — func (s *transparentServer) dialTarget(targetAddr string) (net.Conn, error)
