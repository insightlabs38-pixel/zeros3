# LR676: bounded multi-victim compaction under frame pressure

After LR675 found that compacting only the oldest frame did not improve
native reuse, test whether four profitable candidates among the oldest
eight can avoid eviction under an exact 8 MiB backing cap. Only commit
compaction if estimated savings cover the pending shortfall. Third arm
requires a previous hit. Four rotated repetitions; all ranges verified
against the exact target bytes. The 512-frame envelope is intentionally
constructed to put literal-slab backing under pressure.

| Trace | Stock exact raw hits | Batch | Batch, prior hit |
|---|---:|---:|---:|
| Forward | 0 | 0 | 0 |
| Reverse repeat | 174 | 176 | 174 |
| Striped | 1,024 | 1,024 | 1,024 |
| Bounded repeat | 394 | 396 | 394 |

Only two extra hits on each of two traces. Batch copies 157–339 slabs
where there is reuse, and adds roughly 15–19% allocation. Prior-hit
filtering does not recover hits and still adds allocation on bounded
repeat. Timer outliers do not affect these exact counters. Do not
include either policy in the backing-accounting patch.

[Laspias et al., Dual-Density, PVLDB 2026](https://doi.org/10.14778/3860016.3860037)
informs testing pressure-triggered alternate residency; the full paper's
compressed VM tier is not the same mechanism as per-frame slab copying.
