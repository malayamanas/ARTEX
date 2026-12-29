# telemetry/telemetry_test.go

- clearOTelEnv · function · L25-L39 — func clearOTelEnv(t *testing.T)
- otlpSink · struct · L42-L47 — otlpSink
- newOTLPSink · function · L49-L68 — func newOTLPSink(t *testing.T) (*otlpSink, *httptest.Server)
- TestInitDisabledWithoutEndpoint · function · L70-L87 — func TestInitDisabledWithoutEndpoint(t *testing.T)
- TestSDKDisabledWins · function · L89-L101 — func TestSDKDisabledWins(t *testing.T)
- TestInitEnabledExportsToEndpoint · function · L103-L141 — func TestInitEnabledExportsToEndpoint(t *testing.T)
- TestInitUnreachableEndpointDoesNotBlock · function · L143-L165 — func TestInitUnreachableEndpointDoesNotBlock(t *testing.T)
- TestContentModeFromEnv · function · L167-L182 — func TestContentModeFromEnv(t *testing.T)
- exportedBigAttributeLength · function · L186-L214 — func exportedBigAttributeLength(t *testing.T) int
- TestContentAttributeTruncatedByDefaultLimit · function · L216-L221 — func TestContentAttributeTruncatedByDefaultLimit(t *testing.T)
- TestInvalidLengthLimitKeepsDefaultCap · function · L223-L229 — func TestInvalidLengthLimitKeepsDefaultCap(t *testing.T)
- TestValidLengthLimitIsHonoured · function · L231-L237 — func TestValidLengthLimitIsHonoured(t *testing.T)
- TestTracerIgnoresGlobalProviderWhenDisabled · function · L241-L259 — func TestTracerIgnoresGlobalProviderWhenDisabled(t *testing.T)
- TestProviderName · function · L261-L274 — func TestProviderName(t *testing.T)
- field · function · L277-L284 — func field(m []attribute.KeyValue, key string) attribute.Value
- TestOutputMessages · function · L286-L313 — func TestOutputMessages(t *testing.T)
- TestOutputMessagesTruncatedPerString · function · L317-L362 — func TestOutputMessagesTruncatedPerString(t *testing.T)
