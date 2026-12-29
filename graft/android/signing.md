# android/signing.go

- SigningCertificate · struct · L39-L47 — SigningCertificate
- SigningInfo · struct · L51-L60 — SigningInfo
- inspectSigning · function · L65-L147 — func inspectSigning(apkPath string, files map[string]*zip.File) *SigningInfo
- pkcs7Certificates · function · L155-L201 — func pkcs7Certificates(der []byte) (out [][]byte, cut bool)
- readSigningBlock · function · L206-L268 — func readSigningBlock(apkPath string) (block []byte, unread bool)
- parseSigningBlock · function · L274-L302 — func parseSigningBlock(block []byte) (v2, v3, v31 bool, certs [][]byte, cut bool)
- signerCertificates · function · L309-L346 — func signerCertificates(value []byte) (out [][]byte, cut bool)
- takeLengthPrefixed · function · L350-L361 — func takeLengthPrefixed(b *[]byte) ([]byte, bool)
