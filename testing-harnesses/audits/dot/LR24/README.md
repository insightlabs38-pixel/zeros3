# LR24: Collectable pack geometry under a hard source budget

**Verdict: keep a measured operator profile, not a new default.** A local source pack larger than the rewrite budget can never be rewritten by that budget, regardless of how many passes run. Stock 1 MiB ingest targets reduced final allocated bytes by 81.1% on the bridge and 83.7% on new libarchive releases at the same 4 MiB cap. Natural, unforced sealing still improved 77.8% and 79.8%. A larger budget finishes better instead, if the operator can afford it. No engine patch or format change.

### ext4 file allocation after three expire/reopen epochs

Median of three new stores per cell, bytes; each epoch has exactly two ordinary online maintenance passes. The primary series leaves one in eight archive fragments as current, plus one pinned snapshot-only object.

| Ingest target / source cap | Seal phase / order | curl+nginx bridge | libarchive holdout |
|---|---|---:|---:|
| 32 / 4 MiB | forced, mixed | 19,308,544 | 27,197,440 |
| 8 / 4 MiB | forced, mixed | 19,312,640 | 26,079,232 |
| 2 / 4 MiB | forced, mixed | 5,070,848 | 9,592,832 |
| 1 / 4 MiB | forced, mixed | 3,641,344 | 4,440,064 |
| 32 / 4 MiB | natural, mixed | 19,300,352 | 27,197,440 |
| 1 / 4 MiB | natural, mixed | 4,276,224 | 5,488,640 |
| 32 / 16 MiB | forced, mixed | **3,239,936** | **4,042,752** |
| 2 / 4 MiB | forced, perfect lifetime order | 5,615,616 | 6,025,216 |
| 32 / 4 MiB | forced, perfect lifetime order | 19,312,640 | 27,201,536 |

- **Mechanism:** a soft 2 MiB target can make actual 2.17–2.37 MB sealed sources before headers/tail effects. Two of those don't fit in 4 MiB; a cap-skipped pack above 4 MiB never fits at all. Whole-dead sources retire independently. Distinguish cap skips, per-pass backlog, live-percent admission and unsealed tails.
- **Tradeoff:** 1/4 mixed required 2.37/3.16 MB across maintenance output on the bridge/holdout, vs 3.16/3.94 MB for 32/16. It ended with four sealed packs instead of three; this is not steady-state evidence about pack count, write latency or cold GET cost. Peak stage-sampled holdout allocation was 12.62 MB at 1/4 vs 27.20 MB at 32/4, but 12.20 MB at 32/16. The 16 MiB arm left no packed dead payload. 1/4 left ~394 kB; the original <50% live gate is not removed.
- **Sensitivity and negative control:** keeping about half cuts forced-seal improvements to **24.5% / 31.8%** (natural **20.8% / 31.9%**). Oracle ordering at 2/4 improves the holdout but *worsens* the bridge. Sorting within one oversized pack cannot fix atomic budget starvation at 32/4. Choosing the 1 MiB profile is specific to tight-budget, high-churn, small-object workloads. This is not an archive-representation benchmark.
- **Discard geometry, not a discard implementation:** at the final pre-pass boundary, 4 KiB-aligned interiors of dead records totaled 14,807,040 B from 16,030,411 B on the bridge (282 ranges) and 21,553,152 B from 23,108,520 B on the holdout (366 ranges), 32/4 mixed. Scan authoritative liveness, skip dictionaries and open packs, never modify files. Whole-pack hashing forbids interpreting these intervals as an in-place production optimization.
- **Evidence:** 72 primary + 56 sensitivity/filesystem runs; 2 additional race runs and 19 affected tests passed. The 130 tests made 8,072 successful signed whole/range checks, with one expired 404 and snapshot-only exact read after each of 390 reopens. Allocation result ordering held on tmpfs; ext4 is the scored filesystem. Go 1.27.0, DF37 `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`.

[Reproduce](REPRODUCE.md) · [Frozen design](FREEZE.md) · [Literature](LITERATURE.md) · [Raw receipts](raw/) · [Harness](code/)
