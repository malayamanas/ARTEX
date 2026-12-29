# sandbox/adbfilter.go

- relayADBFiltered · function · L23-L25 — func relayADBFiltered(client net.Conn, clientBuf *bufio.Reader, upstream net.Conn, serial string) (int64, bool)
- relayADBFilteredWith · function · L27-L135 — func relayADBFilteredWith(client net.Conn, clientBuf *bufio.Reader, upstream net.Conn, serial string, relay func(net.Conn, io.Reader, net.Conn) int64) (int64, bool)
- ADBRelaySmartStatusPayload · function · L140-L155 — func ADBRelaySmartStatusPayload(client, upstream net.Conn) (int64, bool, error)
- ADBRelayTransportAck · function · L162-L187 — func ADBRelayTransportAck(client, upstream net.Conn, tport bool) (bool, error)
- relayADBStatusFrame · function · L189-L212 — func relayADBStatusFrame(client, upstream net.Conn) (int64, bool, error)
- ADBRelayWaitForDevice · function · L219-L232 — func ADBRelayWaitForDevice(client, upstream net.Conn, waitTimeout time.Duration) (int64, bool, error)
