# chatbridge/outbound_url_credentials_test.go

- fixtureURL · function · L14-L16 — func fixtureURL(scheme, user, password, rest string) string
- TestSafeTextMasksCredentialsWithReservedCharacters · function · L22-L41 — func TestSafeTextMasksCredentialsWithReservedCharacters(t *testing.T)
- TestSafeTextKeepsOrdinaryURLs · function · L45-L64 — func TestSafeTextKeepsOrdinaryURLs(t *testing.T)
- TestSafeTextKeepsURLsThatOnlyLookLikeCredentials · function · L70-L81 — func TestSafeTextKeepsURLsThatOnlyLookLikeCredentials(t *testing.T)
- TestSafeTextMasksTheWholeCredentialWhenThePasswordHoldsAt · function · L86-L98 — func TestSafeTextMasksTheWholeCredentialWhenThePasswordHoldsAt(t *testing.T)
- TestSafeTextMasksNestedAndMarkedCredentials · function · L105-L120 — func TestSafeTextMasksNestedAndMarkedCredentials(t *testing.T)
- TestMaskURLUserinfoLinear · function · L124-L141 — func TestMaskURLUserinfoLinear(t *testing.T)
- TestSafeTextKeepsTextAfterTheURL · function · L145-L151 — func TestSafeTextKeepsTextAfterTheURL(t *testing.T)
- TestSafeTextMasksABracketedCredential · function · L155-L159 — func TestSafeTextMasksABracketedCredential(t *testing.T)
- TestSafeTextMasksAPasswordHoldingADelimiter · function · L164-L176 — func TestSafeTextMasksAPasswordHoldingADelimiter(t *testing.T)
- TestSafeTextLeavesAnAddressOrAPlainPathAlone · function · L181-L192 — func TestSafeTextLeavesAnAddressOrAPlainPathAlone(t *testing.T)
- TestSafeTextMasksANumericPasswordPrefix · function · L197-L208 — func TestSafeTextMasksANumericPasswordPrefix(t *testing.T)
- TestSafeTextMasksANestedURLWithoutEatingItsHost · function · L212-L218 — func TestSafeTextMasksANestedURLWithoutEatingItsHost(t *testing.T)
- TestSafeTextBareSchemeAndBracketedCredentials · function · L224-L256 — func TestSafeTextBareSchemeAndBracketedCredentials(t *testing.T)
- TestSafeTextUnclosedBracketStaysLinear · function · L261-L271 — func TestSafeTextUnclosedBracketStaysLinear(t *testing.T)
