# server/auth_jwt_test.go

- testJWTClaims · function · L11-L22 — func testJWTClaims(iss string, aud []string, pwd int64) sessionClaims
- signTestJWT · function · L24-L31 — func signTestJWT(t *testing.T, method jwt.SigningMethod, key any, c sessionClaims) string
- TestSignJWTSetsIssuerAndAudience · function · L34-L56 — func TestSignJWTSetsIssuerAndAudience(t *testing.T)
- TestVerifyJWTClaimsAndAlgorithm · function · L58-L83 — func TestVerifyJWTClaimsAndAlgorithm(t *testing.T)
- TestVerifyJWTLegacyTokenPasswordVersion · function · L86-L95 — func TestVerifyJWTLegacyTokenPasswordVersion(t *testing.T)
