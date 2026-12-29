# traffic/encoding_test.go

- TestCompressedResponseIsSearchable · function · L26-L70 — func TestCompressedResponseIsSearchable(t *testing.T)
- TestCompressedBodyIndexEncodings · function · L72-L97 — func TestCompressedBodyIndexEncodings(t *testing.T)
- TestDecodeBodyIsBounded · function · L101-L110 — func TestDecodeBodyIsBounded(t *testing.T)
- TestTruncatedCompressedBodyIsIndexed · function · L114-L133 — func TestTruncatedCompressedBodyIsIndexed(t *testing.T)
- TestIndexBodySkipsBinaryContentType · function · L137-L146 — func TestIndexBodySkipsBinaryContentType(t *testing.T)
- TestTrafficGetShowsDecodedResponse · function · L150-L172 — func TestTrafficGetShowsDecodedResponse(t *testing.T)
- TestDecodeBodyKeepsTextOnBadGzipChecksum · function · L175-L186 — func TestDecodeBodyKeepsTextOnBadGzipChecksum(t *testing.T)
- TestDecodedResponseSkipsRequestBlob · function · L190-L219 — func TestDecodedResponseSkipsRequestBlob(t *testing.T)
- TestDecodedResponseSkipsUnencoded · function · L221-L229 — func TestDecodedResponseSkipsUnencoded(t *testing.T)
- TestTrafficGetKeepsCompressedPDFEncoded · function · L233-L252 — func TestTrafficGetKeepsCompressedPDFEncoded(t *testing.T)
- TestDecodeBodyFullMultipleContentEncodingLines · function · L254-L289 — func TestDecodeBodyFullMultipleContentEncodingLines(t *testing.T)
- TestDecodedResponseFullReadsAllContentEncodingLines · function · L291-L313 — func TestDecodedResponseFullReadsAllContentEncodingLines(t *testing.T)
