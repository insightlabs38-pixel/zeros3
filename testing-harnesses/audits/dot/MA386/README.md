# MA386: Fence prepared repacks against the exact retained generation

MA385 tested crash/lease order for one writer. Here an exact immutable pack preparation is insufficient: another writer can publish a catalog or a new snapshot after the proof. The test stages and validates native pack trees outside the compare-and-publish lock. Under the writer lock it compares both the monotonic catalog epoch and the exact ordered retained snapshot identities. A locator-only rewrite must also preserve those root IDs and hashes in its proposed output; another operation can add a root deliberately.

Five native and two race runs pass four cases: two concurrent equal-predecessor publishers produce one winner; a truly different added root makes the earlier candidate stale and remains readable; A→B→A cannot revive a prepared epoch; and a locator-only caller cannot remove a root or replace it with a valid different tree. Full native metadata trees verify after each currently visible catalog. Tests use new temporary stores, no real source packs are removed, and no engine path was changed.

Potential port still needs to integrate actual writer/reader locks, durable holds on staged or shared packs, root publication fences and restart tests. Run with MA379 zeros3.go: go test -v -run '^TestMA386GenerationFence$' zeros3.go ma385_metadata_pack_publication_test.go ma386_generation_compare_test.go.
