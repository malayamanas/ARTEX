# db/intent_delete_test.go

- mustIntent · function · L6-L13 — func mustIntent(t *testing.T, es *ExplorationStore, summary string) int64
- mustNode · function · L15-L22 — func mustNode(t *testing.T, es *ExplorationStore, kind, summary string) int64
- mustLink · function · L24-L29 — func mustLink(t *testing.T, es *ExplorationStore, from int64, rel string, to int64)
- gone · function · L31-L38 — func gone(t *testing.T, es *ExplorationStore, id int64) bool
- TestSoftDeleteIntent · function · L41-L85 — func TestSoftDeleteIntent(t *testing.T)
- TestHardDeleteCascadesExclusiveDescendants · function · L89-L123 — func TestHardDeleteCascadesExclusiveDescendants(t *testing.T)
- TestHardDeletePreservesSharedAndGoal · function · L127-L174 — func TestHardDeletePreservesSharedAndGoal(t *testing.T)
