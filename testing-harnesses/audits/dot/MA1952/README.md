# MA1952: Faster exact shortlist keys, with one cold cache generation

Encode one target's shared discount vector once. For small keys,
pre-size the original preimage. For larger keys, stream exactly
the same length-prefixed preimage into SHA-256. Nonaliased
vectors use the old materialized path. With the same domain,
every key byte and SHA remains exact.

256 wide keys used 830.15→10.98 MB cumulative allocation and
794.62→123.54 ms median CPU in the isolated native fixture;
small and mid sized keys also improved. No whole-optimizer claim.

**Upgrade tradeoff:** the conservative producer analysis changes
the D/E namespaces because the production declaration changed.
Do not override it. A baseline executable seeded 16 shortlist
entries. The patched executable missed those 16 on first run,
created 16 in its new namespace, then hit all 16 with zero
misses on its next run. The canonical graph digest was identical
throughout. Old entries were still physically present in the
fixture. Consider taking this patch with another already-planned
D/E cache invalidation; this is separate from the B7 posting and
workspace bundle.

Seven focused tests, six race tests, both Linux builds and zero-fuzz
application passed. The arm64 target was cross-compiled. See
`reproduce.sh` for key tests and the three-process upgrade proof.
