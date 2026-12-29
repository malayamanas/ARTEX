# traffic/socks5_udp_test.go

- startUDPEchoServer · function · L23-L53 — func startUDPEchoServer(t *testing.T, addr string) (*net.UDPConn, *atomic.Int32)
- socks5UDPAssociate · function · L55-L143 — func socks5UDPAssociate(t *testing.T, proxyAddr string, useAuth bool, atyp byte, dstHost string, dstPort int) (net.Conn, *net.UDPAddr, byte)
- makeClientUDPPacketIPv4 · function · L145-L155 — func makeClientUDPPacketIPv4(ip net.IP, port int, frag byte, payload []byte) []byte
- makeClientUDPPacketDomain · function · L157-L166 — func makeClientUDPPacketDomain(domain string, port int, payload []byte) []byte
- waitForUDPDatagrams · function · L168-L184 — func waitForUDPDatagrams(t *testing.T, tr *Traffic, want int) []RawUDPDatagram
- TestSOCKS5UDPHeaderParsingAndBuild · function · L186-L245 — func TestSOCKS5UDPHeaderParsingAndBuild(t *testing.T)
- TestSOCKS5UDPFlagOffMeansNoListenerAndRefusesAssociate · function · L247-L308 — func TestSOCKS5UDPFlagOffMeansNoListenerAndRefusesAssociate(t *testing.T)
- TestSOCKS5UDPAssociateRelayStoreAndControlConnClose · function · L310-L443 — func TestSOCKS5UDPAssociateRelayStoreAndControlConnClose(t *testing.T)
- TestSOCKS5UDPPolicyPerDestinationTargetGateAndGovernor · function · L445-L625 — func TestSOCKS5UDPPolicyPerDestinationTargetGateAndGovernor(t *testing.T)
- TestSOCKS5UDPAssociationBoundsAndBlobSpill · function · L627-L750 — func TestSOCKS5UDPAssociationBoundsAndBlobSpill(t *testing.T)
- TestSOCKS5UDPPacedDestinationDoesNotBlockOthers · function · L754-L812 — func TestSOCKS5UDPPacedDestinationDoesNotBlockOthers(t *testing.T)
- TestSOCKS5UDPGateDecidesAroundPacing · function · L817-L848 — func TestSOCKS5UDPGateDecidesAroundPacing(t *testing.T)
