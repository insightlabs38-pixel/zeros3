# MA307: Avoid rescanning the registered cache map on large eviction bursts

**Selected for large local pressure bursts.** The cache lock freezes file
ranks and in-flight state during eviction. Up to 16 removals retain the
incumbent selection loop. Large remaining work with ≥256 registered files
uses one private ordering by the same recency rank. No new eviction policy,
persisted bytes, integrity assumptions, or asynchronous lifecycle. The
unregistered restart-directory fallback is unchanged.

| Registered files / removed | Candidate / stock wall | A/A | Candidate extra heap |
|---|---:|---:|---:|
| 256 / 1 | .841 | .826 | 0 |
| 1,024 / 11 | .963 | .973 | 0 |
| 1,024 / 100 | .570 | 1.230 | ~24.6 KB |
| 4,096 / 39 | .726 | 1.210 | ~98.3 KB |
| 4,096 / 1,000 | .162 | .959 | ~98.3 KB |
| 4,096 / 3,300 | .211 | 1.016 | ~98.3 KB |

Five rotated repetitions, real ext4 one-block files, no setup in the timed
interval. At 1,000 evictions the lock-held operation medians were about
52.3 ms stock and 9.1 ms candidate. This fixtures the eviction operation;
not a frequency argument or a sustained server throughput measurement.

All 90 cases reproduced the exact survivors and physical file disposition.
Keepers, in-flight entries, bulk-to-untracked fallback, stopped unlink
failure, restart, corruption, torn slots, and open-handle bound are
covered. The first extracted stock helper missed a standard import;
the failed build is saved separately from the corrected comparison.

F12's old handle test passes its readback and descriptor bound but expects
logical slot bytes. It fails identically before and after this patch on
physical accounting (40,960,000 actual vs 32,784,000 logical on 2,000 files).
The existing test remained untouched. The companion verifies physical bytes,
exact reopen payloads, forget, and bounded/closed handles, including under race.
