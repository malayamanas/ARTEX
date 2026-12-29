# intercept/target_prompt_test.go

- promptRequest · function · L9-L15 — func promptRequest(host string, port int) TargetRequest
- requirePromptLines · function · L17-L24 — func requirePromptLines(t *testing.T, got string, lines ...string)
- requirePromptOmits · function · L26-L33 — func requirePromptOmits(t *testing.T, got string, fragments ...string)
- TestTargetReasonDescribesDirectActionsAndLocations · function · L35-L99 — func TestTargetReasonDescribesDirectActionsAndLocations(t *testing.T)
- TestTargetReasonDistinguishesDataFromDestinations · function · L101-L188 — func TestTargetReasonDistinguishesDataFromDestinations(t *testing.T)
- TestTargetReasonScopesHTTPDataToItsNetworkCall · function · L190-L251 — func TestTargetReasonScopesHTTPDataToItsNetworkCall(t *testing.T)
- TestTargetReasonUsesNeutralWordingForConnectionAffectingOption · function · L253-L275 — func TestTargetReasonUsesNeutralWordingForConnectionAffectingOption(t *testing.T)
- TestTargetReasonAttributesHTTPDataOnlyToHTTPClients · function · L277-L286 — func TestTargetReasonAttributesHTTPDataOnlyToHTTPClients(t *testing.T)
- TestTargetReasonKeepsBracketedIPv6CurlDestination · function · L288-L296 — func TestTargetReasonKeepsBracketedIPv6CurlDestination(t *testing.T)
- TestTargetReasonUsesNeutralWordingForIndeterminateConnections · function · L298-L356 — func TestTargetReasonUsesNeutralWordingForIndeterminateConnections(t *testing.T)
- TestTargetReasonUsesCommandArgumentWordingForNonNetworkHTTPData · function · L358-L373 — func TestTargetReasonUsesCommandArgumentWordingForNonNetworkHTTPData(t *testing.T)
- TestTargetReasonUsesNeutralWordingForUnrecognizedScript · function · L375-L388 — func TestTargetReasonUsesNeutralWordingForUnrecognizedScript(t *testing.T)
- TestShellSendParseErrorIsIndeterminate · function · L390-L400 — func TestShellSendParseErrorIsIndeterminate(t *testing.T)
- TestTargetReasonHandlesWrappedNetworkClients · function · L402-L521 — func TestTargetReasonHandlesWrappedNetworkClients(t *testing.T)
- TestTargetReasonCoversWrappedToolsMergedAsksAndArgumentPaths · function · L523-L535 — func TestTargetReasonCoversWrappedToolsMergedAsksAndArgumentPaths(t *testing.T)
- TestTargetReasonEscapesWrappedToolNameLineBreaks · function · L537-L552 — func TestTargetReasonEscapesWrappedToolNameLineBreaks(t *testing.T)
- TestTargetArgumentLocationEscapesControlCharactersInKeys · function · L554-L564 — func TestTargetArgumentLocationEscapesControlCharactersInKeys(t *testing.T)
