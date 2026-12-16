# MA4276: isolated sampler win largely dilutes inside whole repack

Real 106,496 data records across three independently populated tier-hot
raw packs, ordinary hashed manifests and journal roots, including fully,
half- and quarter-live, compressible and entropy controls. Compare
MA4260's read-only mask with the incumbent in the actual dry-run policy
and apply, with one repeatable sealed store snapshot and no reflinks.
Logical pack IDs, all selection counters, estimator bytes, exact signed
whole/range data after reopening, and ext4 allocations match.

Four pairs per cold/warm dry-run lane: default and recompress each
allocated about **9.03 → 8.55 MB** (−5.3%). Warm elapsed won three
of four pairs in both modes; cold won one of four default and two
of four recompress. The single actual apply pair selected the same
source, probed 41,346 bytes and wrote the same 5,566,825 bytes of
replacement packs. Both reclaimed **28,614,656 allocated ext4 bytes**
across the actual before/after pack inventory. Apply allocated 77.67
→ 77.12 MB, with one observed elapsed result 337 → 356 ms.

This does not support a reliable whole-repack time improvement or
different policy. Keep MA4260's isolated sampling/allocator evidence
separate, not as a release recommendation. The first failed fixture
attempt used independently rebuilt stores and is documented in
initial-fixture.md; the corrected apply uses one frozen state.
