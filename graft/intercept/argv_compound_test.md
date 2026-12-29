# intercept/argv_compound_test.go

- bashInput · function · L12-L15 — func bashInput(cmd string) []byte
- matchSingleArgvRule · function · L17-L30 — func matchSingleArgvRule(action, pattern, toolName string, input []byte) (Decision, bool)
- TestArgvDenyAndAskCompoundAndWrapped · function · L32-L245 — func TestArgvDenyAndAskCompoundAndWrapped(t *testing.T)
- TestArgvDenyMultiTokenAndPathRules · function · L247-L275 — func TestArgvDenyMultiTokenAndPathRules(t *testing.T)
- TestArgvAllowRemainsStrict · function · L277-L299 — func TestArgvAllowRemainsStrict(t *testing.T)
- TestArgvCompoundMalformedInputDoesNotPanic · function · L301-L334 — func TestArgvCompoundMalformedInputDoesNotPanic(t *testing.T)
- TestArgvPriorityPreservedWithCompoundDeny · function · L336-L353 — func TestArgvPriorityPreservedWithCompoundDeny(t *testing.T)
- TestArgvDenyDecodesANSICQuoting · function · L356-L365 — func TestArgvDenyDecodesANSICQuoting(t *testing.T)
- TestUnescapeANSIC · function · L367-L385 — func TestUnescapeANSIC(t *testing.T)
- TestTextRulesMatchShellDecodedCommand · function · L390-L475 — func TestTextRulesMatchShellDecodedCommand(t *testing.T)
- TestBashDecodedBraceExpansionAndQuotedExpansionBuiltinDeny · function · L477-L544 — func TestBashDecodedBraceExpansionAndQuotedExpansionBuiltinDeny(t *testing.T)
