# MA18: cache the exact optimizer pending-family deadline

**Held independent candidate, not native acceptance, no cumulative work.** DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e`. Native nextDue scans up to 1,024 pending families under its mutex, while native foreground object mutations call note. The candidate remembers the exact minimum and its owning family, invalidates when an updated minimum moves later, when a table collapses or a slice finishes, and detects changes to settle/max-delay and whole-store identity. An earlier new deadline updates the minimum directly. The normal due-work selection, overflow, failure backoff, duty accounting and lifecycle remain untouched. No resource or correctness checks are weakened.

A deterministic differential test of 20,000 actual native note/take/finish/sweep transitions, including backward logical time, mutable policy values, bounded-table collapse and every slice outcome, compares nextDue to an independently computed full scan. Both arms pass. Direct 12,000-note pricing compares scan frequency; exact native signed HTTP PUTs of real LogHub fragments to 64, 512 and 2,048 distinct families exercise the actual store's optimizer-note path, with four workers and a drain of real pending-family pokes matching the runner's recomputation behavior while the long settle interval means no work is due. Separate existing-family requests exercise non-new writes. A full native deep verify follows each store case. Four arm-rotated independent processes at GOMAXPROCS 2.

| Actual signed new-family writes | Median stock due-check cumulative wall | Candidate | Stock whole elapsed | Candidate |
|---|---:|---:|---:|---:|
| 64 | 0.136 ms | 0.020 ms | 9.6 ms | 22.9 ms |
| 512 | 6.41 ms | 0.124 ms | 43.9 ms | 54.3 ms |
| 2,048 | 50.25 ms | 0.69 ms | 196.5 ms | 475.1 ms |

The candidate dramatically reduces the direct measured scan burden with similar real poke counts and family populations. However, full service wall and p99 were worse across new-family arms (2,048 writes p99 1.78→14.0 ms). Direct 1,024-family CPU for check-per-note is 534→414 ms; every 16 notes 33.0→27.9 ms; every 256 notes 7.09→1.99 ms, note-only 0.805→0.761 ms. Small direct panels are mixed. Some whole-service difference is too large to attribute to the measured candidate operations and cloud timing varies substantially, but that is not sufficient evidence for accepting a new scheduler state cache.

Keep the exact candidate and all negative/positive receipts. A further evaluation should use same-process arm rotation with a test-only bypass and matched pacing under a live runner, then separately run existing DF27 lifecycle and foreground cases plus race/identity qualification. Do not ship the candidate based on the local due-check metric alone.

Reproduce from the exact pinned owner or apply candidate.patch independently. Use Go 1.27.0, code file, ZEROS3_SCHED97_ROOT containing f49-measure/data/HDFS_2k.log (corpus provenance in unit059), run TestBacklogSched97Exact, TestBacklogSched97Native, TestBacklogSched97Pricing. Native exact differential and all actual signed/deep verification panels passed in both arms. No production or cumulative change.
