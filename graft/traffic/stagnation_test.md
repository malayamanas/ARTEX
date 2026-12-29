# traffic/stagnation_test.go

- stagnationSample · function · L8-L14 — func stagnationSample(status int, skeleton, body, exchange string) StagnationSample
- TestStagnationDefaultRepeatIs25 · function · L16-L38 — func TestStagnationDefaultRepeatIs25(t *testing.T)
- TestStagnationTiers25_75_150 · function · L40-L58 — func TestStagnationTiers25_75_150(t *testing.T)
- TestStagnationResetsOnNewSignature · function · L60-L79 — func TestStagnationResetsOnNewSignature(t *testing.T)
- TestStagnationDoesNotBlockChanging200Scalars · function · L81-L107 — func TestStagnationDoesNotBlockChanging200Scalars(t *testing.T)
- TestCompactOKValuesFieldsAndNoValues · function · L109-L149 — func TestCompactOKValuesFieldsAndNoValues(t *testing.T)
- TestCompactOKValuesDetectsChangesBeyondReportingLimits · function · L151-L174 — func TestCompactOKValuesDetectsChangesBeyondReportingLimits(t *testing.T)
- TestCompactOKValuesKeepsRepeatedHTMLInputsDistinct · function · L176-L190 — func TestCompactOKValuesKeepsRepeatedHTMLInputsDistinct(t *testing.T)
- TestStagnationDoesNotTreatTruncatedEqualPrefixAsStagnant · function · L192-L206 — func TestStagnationDoesNotTreatTruncatedEqualPrefixAsStagnant(t *testing.T)
- TestStagnationEventCurrentBecomesStaleAfterOracleChange · function · L208-L239 — func TestStagnationEventCurrentBecomesStaleAfterOracleChange(t *testing.T)
- TestStagnationEventCurrentBecomesStaleAcrossSignatureChange · function · L241-L263 — func TestStagnationEventCurrentBecomesStaleAcrossSignatureChange(t *testing.T)
- TestStagnationDoesNotBlockChanging4xxOr5xxErrorOracles · function · L265-L294 — func TestStagnationDoesNotBlockChanging4xxOr5xxErrorOracles(t *testing.T)
