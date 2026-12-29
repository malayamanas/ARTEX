# traffic/raw_udp.go

- RawUDPDatagram · struct · L12-L23 — RawUDPDatagram
- RawUDPFilter · struct · L26-L33 — RawUDPFilter
- newRawUDPDatagramID · method · L35-L38 — func (t *Traffic) newRawUDPDatagramID(ts time.Time) string
- RecordRawUDPDatagram · method · L44-L92 — func (t *Traffic) RecordRawUDPDatagram(rec RawUDPCapture, previewBytes int) (string, error)
- GetRawUDPDatagram · method · L96-L116 — func (t *Traffic) GetRawUDPDatagram(id string) (*RawUDPDatagram, error)
- ListRawUDPDatagrams · method · L120-L186 — func (t *Traffic) ListRawUDPDatagrams(f RawUDPFilter) ([]RawUDPDatagram, int, error)
- CountRawUDPDatagrams · method · L190-L211 — func (t *Traffic) CountRawUDPDatagrams(assocID, host string) (int, error)
