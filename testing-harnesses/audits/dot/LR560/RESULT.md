# LR560 | Shared maintenance reports on release archives

Holdout for [LR559](../LR559/): use two pinned DEFLATE ZIP revisions from [LR548](../LR548/) (hashes in raw/input.log), 128 KiB release keys, 192 overlapping slices, retained old versions, a 14-entry snapshot of the older release, and an active multipart upload. Share only within an exclusive sealed read-only observation. Add sharing of the loose-file totals that GC already counts, but keep both reports' downstream logic independently intact.

| Layout/metric | Separate | Shared mark | Shared mark, pack usage and loose totals |
|---|---:|---:|---:|
| Loose, allocated MB | 2.521 | 1.728 | 1.312 |
| Loose, process CPU ms | 8.55 | 5.81 | 4.17 |
| Packed, allocated MB | 0.828 | 0.427 | 0.418 |
| Packed, process CPU ms | 2.30 | 0.84 | 1.35 |

All 42 complete report pairs and signed 128 KiB bodies matched. Both layouts pick up a new object after an intervening mutation by taking a fresh observation. The pack-usage/loose-total reuse is useful on loose layouts but largely incidental when packed; leave it out of a first general implementation. No reuse between commands or across commits, no change to a deletion decision, no device I/O claim. Keep as a paired reporting prototype until there is a real combined caller.

Reproduce: apply the MA1697 patch against DF77/78, then LR559 and LR560 generators to that disposable engine (in order). Recreate the pinned archives with the LR548 fixture tooling, confirm input hashes, and compile lr560_test.go with the MA1653 extracted signing/fixture helpers. First run used a trailing slash with an API that adds its own separator; only the fixture prefix was corrected before the recorded run.
