# MA2709: reuse whole-verification grouping scratch

Apply the add-on to MA2705 engine `c0384497b24ef7e1b7c8ce029e976dab1ad9135a`.
Reuse one digest-position array for both grouping and next-use planning.
Planning initializes every touched element before reading it. Healthy
passes no longer reserve the bad-chunk bitmap and member joining sizes
its result once. No scheduler or issue semantics change.

| Digest table | Stock group + plan | One scratch array |
|---|---:|---:|
| 262,144 entries | 10.55 ms / 7.05 MB | 12.08 ms / 6.00 MB |
| 1,048,576 entries | 11.87 ms / 13.34 MB | 10.94 ms / 9.15 MB |

Five-run controlled medians. At the larger size the measured allocation
difference is one 4 MiB array. The smaller timing lane is slower; this
is a memory improvement, not a uniform speed claim. The allocation
measurement here isolates grouping and planning, not healthy bitmap or
member joining. The engine's exact corruption and window reports are
separate correctness checks.

Five focused and five race checks passed. This source-only add-on
needs the normal source-stamp refresh when composing a sealed stack.
