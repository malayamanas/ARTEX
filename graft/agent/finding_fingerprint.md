# agent/finding_fingerprint.go

- findingFingerprintMatch · struct · L21-L25 — findingFingerprintMatch
- FindingFingerprint · function · L47-L67 — func FindingFingerprint(in db.RecordFindingInput) string
- normalizeFingerprintToken · function · L69-L76 — func normalizeFingerprintToken(s string) string
- canonicalFindingAssetKey · function · L83-L117 — func canonicalFindingAssetKey(assetIDs []int64, corpus string) (key string, host string)
- canonicalURLHost · function · L122-L145 — func canonicalURLHost(u *url.URL) string
- canonicalFindingEndpointKey · function · L155-L234 — func canonicalFindingEndpointKey(corpus string, host string) string
- splitPathAndQuery · function · L236-L244 — func splitPathAndQuery(raw string) (string, []string)
- normalizeEndpointPath · function · L246-L260 — func normalizeEndpointPath(p string) string
- sortedQueryParamNames · function · L262-L277 — func sortedQueryParamNames(rawQuery string) []string
- dedupSortedStrings · function · L279-L293 — func dedupSortedStrings(in []string) []string
- isDismissedFindingStatus · function · L295-L302 — func isDismissedFindingStatus(status string) bool
- fingerprintDuplicate · method · L307-L399 — func (t *ToolSet) fingerprintDuplicate(in db.RecordFindingInput) (findingFingerprintMatch, bool)
