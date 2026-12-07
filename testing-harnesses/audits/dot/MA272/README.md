# MA272 complete: a higher manifest inline cutoff loses after version expiry

**NEGATIVE_WITH_EVIDENCE, default unchanged.** Compared native binary manifest admission thresholds of 64/96/128/192 KiB on ext4, two controlled families (wide metadata on narrow objects and wide chunk lists). Per cell 30 objects, real root commits, two verified loads, reopen and deep Verify. Active segments were sealed for native offline GC after 24 deletions and history expiry; six exact survivors kept. A separate run then applied raw native repack with below 60% live utilization.

| Native manifest/pack footprint | 64 KiB cutoff | 192 KiB cutoff |
|---|---:|---:|
| All live, both cohort ranges | 3,395,584 B | 3,317,760–3,321,856 B |
| Files storing manifest data, all live | 25 | 1 |
| After 80% expiry, GC only | 856,064 B | 3,321,856 B |
| After expiry plus repack | 626,688 B | 610,304–614,400 B |
| Repack writer bytes | 115,360–115,510 B | 610,194–610,562 B |

The larger cutoff saves ~2.2% initially and still modestly after a rewrite. With ordinary GC and no rewrite, one pack pins about 3.88× more physical bytes. Matching the smaller footprint then requires ~5.28× the native replacement writes. Native reads and exact reopens passed; raw wall observations are nonqualifying single-acquisition results. No disk-size requirement beyond a bounded scratch corpus and no rows or metadata copied from private workloads.

Keep the 64 KiB default. A reevaluation needs better lifetime grouping or a compatible reclaim strategy, plus read and rewrite receipts over authentic histories. Do not mutate dead ranges in existing sealed packs without reviewing exact body/footer identity and repair compatibility.
