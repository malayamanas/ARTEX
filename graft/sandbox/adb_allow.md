# sandbox/adb_allow.go

- ParseADBAllowEndpoints · function · L27-L45 — func ParseADBAllowEndpoints(raw string) (valid []netip.AddrPort, dropped []string)
- parseADBAllowEndpoint · function · L47-L69 — func parseADBAllowEndpoint(raw string) (netip.AddrPort, bool)
- validADBAllowAddr · function · L71-L86 — func validADBAllowAddr(addr netip.Addr) bool
- FormatADBAllowEndpoints · function · L89-L95 — func FormatADBAllowEndpoints(eps []netip.AddrPort) string
- ADBDeviceConfigured · function · L104-L110 — func ADBDeviceConfigured() bool
- IsADBEndpoint · method · L114-L125 — func (p *EgressPolicy) IsADBEndpoint(addr netip.Addr, port int) bool
