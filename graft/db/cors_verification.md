# db/cors_verification.go

- ValidateBrowserOrigin · function · L18-L60 — func ValidateBrowserOrigin(raw string) error
- validSerializedScheme · function · L62-L73 — func validSerializedScheme(scheme string) bool
- splitSerializedAuthority · function · L75-L97 — func splitSerializedAuthority(authority string) (host, port string, hasPort bool, err error)
- validateSerializedHost · function · L99-L128 — func validateSerializedHost(host string) error
- isNumericLabel · function · L132-L142 — func isNumericLabel(label string) bool
- isSerializedDomainLabel · function · L144-L154 — func isSerializedDomainLabel(label string) bool
- isLowerAlphaNum · function · L156-L158 — func isLowerAlphaNum(c byte) bool
- validateSerializedPort · function · L160-L174 — func validateSerializedPort(port string) error
- defaultOriginPort · function · L176-L187 — func defaultOriginPort(scheme string) string
- ValidateCORSProof · function · L191-L220 — func ValidateCORSProof(reqHeaders, respHeaders http.Header) error
- ValidateCORSProofHeads · function · L224-L234 — func ValidateCORSProofHeads(reqHead, respHead string) error
- IsCORSFinding · function · L239-L248 — func IsCORSFinding(vulnClass string) bool
- singleHeaderValue · function · L250-L259 — func singleHeaderValue(headers http.Header, name string) (string, error)
- singleHeaderValueOptional · function · L261-L270 — func singleHeaderValueOptional(headers http.Header, name string) (string, error)
- headerValues · function · L275-L283 — func headerValues(headers http.Header, name string) []string
- parseStoredHeaders · function · L288-L301 — func parseStoredHeaders(raw string) (http.Header, error)
