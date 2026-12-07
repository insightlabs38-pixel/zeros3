# LR176: Actual eviction-burst geometry and stale restart occupancy

**Measured incumbent; no new policy.** Drove the real remote disk cache through
33,792 page-write attempts on ext4, across three budgets × four generated object mixes.
Logged 997 eviction bursts. Physical blocks and cache accounting matched in
all 12 final cells, and tested recent survivors read byte-for-byte.

| Budget | Unique-page objects: burst count / maximum | Uneven object sizes: count / maximum | Reopen + disjoint objects: old survivors |
|---|---:|---:|---:|
| 2 MiB | 272 / 10 | 258 / 10 | 92 of 98 |
| 8 MiB | 59 / 41 | 55 / 35 | 368 of 383 |
| 32 MiB | 8 / 164 | 6 / 31 | 1,408 of 1,408 |

The 8 and 32 MiB steady unique-object lanes contained 67 events with ≥256
registered files before the put and >32 registered evictions. This is an
observed pressure proxy for the MA307 batch path, not an exact count of its
dispatches. The one-growing-object lane cannot evict itself: 2,689/2,305/770
cache writes skipped at 2/8/32 MiB, so faster victim search would not fix it.

At 32 MiB after reopen, none of the first epoch's 1,408 untouched files was
evicted; 1,312 second-epoch files were evicted instead, retaining only 96 of
1,408 new files. The existing path removes registered candidates before looking
at unregistered files. This establishes a phase-shift risk, not that discarding
all old files is generally better. Test same-hotset restart, partial overlap,
scan pollution and disjoint epochs before any policy change.

- [CacheLink, June 2026](https://www.mdpi.com/2079-9292/15/13/2751) separates
  secondary-cache policy, foreground overhead and remote savings. Here we
  similarly separate removal cost (MA307/308) from occupancy.
- [3L-Cache, FAST 2025](https://www.usenix.org/system/files/fast25-zhou-wenbin.pdf)
  measures eviction-policy CPU cost against saved misses; large cohorts here
  show why dispatch overhead depends on which allocation constraint triggers it.
- [PaperCache, HotStorage 2025](https://www.eecg.toronto.edu/~stumm/Papers/Shakiba-HotStorage25.pdf#page=1)
  models phase-specific policies. It does not establish the right restart-admission
  tradeoff for a physical page cache with checksummed slots.
- [Stream-Aware Block-Level Buffering, 2026](https://www.mdpi.com/2076-3417/16/2/838)
  separates per-stream eviction from global pressure, on a flash simulator.
  Treat the global budget and the single kept object as separate constraints.
