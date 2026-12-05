# MA70: decoded-window cache mechanics and native bit patch
Pin DF39 a87a40f2; primary scope zeros3.go 99,476–100,148 (through complete
bitPatchApplyFrame). Inspect downstream splice-cache call separately; don't
count that as contiguous coverage. LR43 and the GF2 qualification are prior controls.
1. Replay exact window hits, cold/ghost scans, probation, promotion, concentrated
   shard contention, independent hits, concurrent fills and corrupted-window
   fallback. Isolate repeated shard locking, protected-list handoff/reallocation,
   CRC critical-section cost and long FIFO churn. No weaker integrity or budget.
2. Trace actual bit-patch construction, per-frame loads and exact crops.
   Inspect GF2 seeds, matching, aligned/shifted output, member boundary copies
   and bounded source decode work. Use checked exact sources and compare
   byte-identical programs and verified reconstructed output.
3. Compare independent patch toggles and interactions. Apply ordinary B9 and
   GF2 materialization tests, read/write short controls, exact lab checks and
   race where synchronization changes. Keep regressions separate from coverage.
