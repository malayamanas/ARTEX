# traffic/socks5_udp.go

- RawUDPCapture · struct · L40-L47 — RawUDPCapture
- parseSOCKS5UDPHeader · function · L61-L108 — func parseSOCKS5UDPHeader(pkt []byte) (atyp byte, host string, port int, payload []byte, err error)
- buildSOCKS5UDPPacket · function · L112-L126 — func buildSOCKS5UDPPacket(srcIP net.IP, srcPort int, payload []byte) ([]byte, error)
- newUDPAssociationID · method · L128-L136 — func (s *socks5Server) newUDPAssociationID(started time.Time) string
- handleUDPAssociate · method · L138-L450 — func (s *socks5Server) handleUDPAssociate(client net.Conn, reqAtyp byte, reqHost string, reqPort int)
- udpDest · struct · L330-L333 — udpDest
- acceptClientUDPSource · method · L452-L473 — func (s *socks5Server) acceptClientUDPSource(from *net.UDPAddr, expectedIP net.IP, expectedPort int, mu *sync.Mutex, pinned **net.UDPAddr) bool
- resolveAndPaceUDP4 · method · L479-L492 — func (s *socks5Server) resolveAndPaceUDP4(assocCtx context.Context, targetAddr string) (*net.UDPAddr, error)
- resolveUDP4 · method · L494-L505 — func (s *socks5Server) resolveUDP4(ctx context.Context, targetAddr string) (*net.UDPAddr, error)
- recordUDPCapture · method · L507-L517 — func (s *socks5Server) recordUDPCapture(rec RawUDPCapture)
