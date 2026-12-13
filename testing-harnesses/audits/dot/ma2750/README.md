# MA2750: don't rewrite full groups just to reproduce their seal index

The old live-ratio denominator includes the seal and trailer,
but the numerator counts deciding data/tomb frames only. With
short records, a full group with no obsolete frames can look
below the 75% threshold and be rewritten every pass.

Across 32 physical traces, measured over three passes each:

| Fixture | Old → guarded frames copied | End layout |
|---|---:|---|
| 16 KiB targets, 24,576 live records | 6,909,000 B → 0 | 141 groups, same bytes |
| default 1 MiB target, 56,000 live records | 15,728,550 B → 0 | 6 groups, same bytes |
| target raised from 16 to 64 KiB | 591,072 B → 197,400 B | both reduce 13 → 4 groups |
| tomb/obsolete-frame control | 404,106 B → 157,356 B | both reduce 16 → 9 groups |

Guard only full, undamaged, all-live groups with no tomb frames.
Useful growth regrouping and actual retirement still run. Final
group counts and byte totals match within each fixture; sequence
names can differ because the redundant writes no longer occur.
Every deciding record and retired identity matched after reopen.
This is native metadata group I/O, not an S3 request benchmark.
A standalone implementation and full B9 checks follow.
