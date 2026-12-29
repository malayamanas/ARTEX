# traffic/decoy_guessed_test.go

- guessedRec · function · L19-L25 — func guessedRec(path string, status int, body string, headers ...string) deceptionRecord
- guessedApp · function · L28-L38 — func guessedApp(headers ...string) []deceptionRecord
- TestGuessedDecoyRoutes · function · L40-L114 — func TestGuessedDecoyRoutes(t *testing.T)
- TestGuessedDecoySignalsNameEveryRoute · function · L117-L141 — func TestGuessedDecoySignalsNameEveryRoute(t *testing.T)
- TestCommentedFileStaysProof · function · L145-L160 — func TestCommentedFileStaysProof(t *testing.T)
- recordGuessedApp · function · L162-L168 — func recordGuessedApp(t *testing.T, tr *Traffic, taskID string)
- exchangeIDOf · function · L170-L177 — func exchangeIDOf(t *testing.T, tr *Traffic, taskID, path string) string
- TestSuspectedDecoysOfTask · function · L179-L235 — func TestSuspectedDecoysOfTask(t *testing.T)
- TestGuessedDecoyLinkedSensitivePathNotMarked · function · L241-L283 — func TestGuessedDecoyLinkedSensitivePathNotMarked(t *testing.T)
- TestSuspectedDecoysFailsClosedWhenBaselineBlobMissing · function · L288-L323 — func TestSuspectedDecoysFailsClosedWhenBaselineBlobMissing(t *testing.T)
- TestSuspectedDecoysReconstructsEvictedBaseline · function · L330-L442 — func TestSuspectedDecoysReconstructsEvictedBaseline(t *testing.T)
