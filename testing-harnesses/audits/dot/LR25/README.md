# LR25: reject liveness misses without skipping locator verification

**Verdict: keep the guarded 16-bit bitmap patch.** It cut process CPU in all three real sparse-holdout stores while preserving the same checked full locator stream, exact per-pack output, and ordinary rewrite budgets. This is an accounting-kernel improvement, not less disk traffic or a measured whole-pass gain. Do not promote it to a dense/default policy without a deployment panel.

### Same checked stream and bytes, fewer membership probes

| Independent acquisition | Verified primaries / exact hash probes after prefix | Warm CPU median stock → patch | Hinted-cold CPU median stock → patch | Median hinted-cold device bytes (both) |
| --- | ---: | ---: | ---: | ---: |
| GNU coreutils 9.7 | 6,014 / 163 | 819 → 577 µs | 815 → 597 µs | 356,352 |
| GNU coreutils 9.11 | 6,408 / 170 | 953 → 779 µs | 966 → 782 µs | 380,928 |
| Zstandard 1.5.7 | 2,376 / 65 | 944 → 805 µs | 1,068 → 844 µs | 151,552 |

Timed exact stock source and integrated patch in the same executable, six rotated pairs per cell. Median paired CPU savings: **15–30% warm**, **10–24% hinted-cold**. Both coreutils releases represent one family; Zstandard is a separate family. Archive fragments were real 2 KiB data, with normal inline manifests, real delete and history prune, and snapshot-retained old data. The standalone prefix filter rejected about 97% of exact probes without reducing the primary count. Equality includes ordered pack identities, live/manifest counts, bytes and utilization.

### Contrasts that change the decision

- **Prefix width and density:** 8-bit saturates quickly; 12-bit saves some checks, 16-bit rejected 130,690/131,072 primaries in the sparsest bridge. The guarded integrated patch reduced CPU 20–24% across three eligible warm bridge densities. Dense fallback results were noisy and did not establish non-inferiority. Operand sorting and copying make a full sorted merge unattractive at high density on this engine.
- **Point order is not verification:** in the 131,072-record cache-disabled hinted-cold stride-128 cell, the same 1,058 point rows took about 415 ms in mark order and 24 ms in sorted order. Sorted order caused about 8.23 MB of physical reads versus 3.67 MB, consistent with sequential access/read-ahead. The healthy point alternative reads only a subset of locator rows. It is not a maintenance substitute, regardless of latency.
- **Remaining cost:** the full stream still uses about **9.51 MB and 140,109 heap allocations per 131,072-primary scan** in the native bridge layout, which includes repeated locations. The patch leaves that unchanged. Next target: per-row allocation and the fixed read buffer per run, not weaker validation. See [design](DESIGN.md).

Qualification: unmodified DF38 parent 7a97e801e273c9a56317590a25b14cfd5549bb70, six full primary documents, stock/patch exact healthy run inventories, 370 signed successes and three expired 404/snapshot-only readbacks after real bounded maintenance. Focused package, race and standalone results are in [raw receipts](raw/).

[Guarded patch](patches/prefix16.patch) · [Methods](LITERATURE.md) · [Reproduce](REPRODUCE.md) · [Freeze](FREEZE.md)
