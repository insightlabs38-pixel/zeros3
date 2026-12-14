# MA2932 · Zero-deciding-frame fast path on real ext4

On exact MA2923, a sealed victim that is still indexed with zero
deciding bytes can skip winner lookups after the ordinary complete
validating scan. Unsealed or nonzero-live victims always use the
existing loop. The reading, CRC validation, file retirement,
tomb and synchronization behavior are not deliberately changed.

Seven paired native runs use the same 64-object, 384-generation
ext4 seed with real tombs. Two victims per trial took the shortcut.
Median paired CPU was 0.771× (six of seven lower), elapsed 0.783×
(all seven lower), and allocated bytes unchanged. All 96 signed
survivor reads, group tree, reports and physical reclaim matched.
This is the repeated-history fixture, not general compaction speed
or reduced read bytes. Keep experimental until a disjoint survivor
holdout, race and simultaneous peer refresh are independently checked.
Reproduce with `bash ma2932/run.sh`.
