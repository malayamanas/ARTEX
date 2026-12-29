# traffic/socks5_auth_test.go

- remoteAddrConn · struct · L14-L17 — remoteAddrConn
- RemoteAddr · method · L19-L19 — func (c remoteAddrConn) RemoteAddr() net.Addr
- negotiateFrom · function · L24-L60 — func negotiateFrom(t *testing.T, remote net.Addr, methods []byte, user, pass string) (selected byte, paced, ok bool)
- result · struct · L31-L31 — result
- TestSOCKS5NonLoopbackClientRefusedForEveryMethod · function · L62-L80 — func TestSOCKS5NonLoopbackClientRefusedForEveryMethod(t *testing.T)
- TestSOCKS5LoopbackClientStillAccepted · function · L82-L96 — func TestSOCKS5LoopbackClientStillAccepted(t *testing.T)
