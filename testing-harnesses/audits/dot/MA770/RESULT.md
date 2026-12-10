# MA770 — Consolidation pricing is not a single row count

Pinned DF63, native fixture: 2,048 objects in a shared starting checkpoint. Two counterbalanced repeats per lane, 1,280 overwrites; one shape updates eight retained keys, the other disperses across distinct keys. All visible roots and sampled archived version counts matched after reopen in all 12 runs. Test-only scaled thresholds; no engine patch.

| Effective row floor | Dispersed rewrites | Logical bytes across rewrites | Reopen suffix | Eight-key rewrites |
|---:|---:|---:|---:|---:|
| 256 | 10 | 2.291–2.292 MB | 0 records | 0 |
| 512 | 4 | 0.925–0.926 MB | 47 records | 0 |
| 1,024 | 2 | 0.472 MB | 256 records | 0 |

The eight-key shape sampled just 16 mutable rows (8 current + 8 history keys) in each setting, even as the mutable history lists grew to 1,280 retained versions. All three floors left those 1,280 records for a reopen. Conversely, lowering the test floor for dispersed updates raised generation-file output almost 4.9×. Counts and logical bytes were repeatable; wall and p95 samples were noisy. No media write-amplification or production tuning claim.

Next control worth testing is a coarse, independent accounting signal for retained-history bytes and journal suffix, priced against measured rewrite volume rather than an unconditional second trigger. First check that a proposed trigger saves enough reopen CPU across distinct workloads to justify generating more bytes.
