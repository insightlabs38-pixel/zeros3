# MA3986: managed spool capacity and oversized-index lifetime

The DF111 memory threshold charges the slices' live lengths,
not the memory-first backing capacities. It can also retain the
first large index after sealing it as a disk run. Compare stock,
capacity-bounded growth, trimming after the first disk run, and
both. Exact sorted records matched an independent stable oracle;
the managed component spill fixture passed ordinary/race.

Charged capacity (payload capacity + 48 B per index slot), not
whole-process heap or transient resize peak:

| Native spool shape | Stock pre-spill | Both changes | Stock → trimmed post-spill index |
|---|---:|---:|---:|
| 50,000 × 6 B, 1 MiB budget | 1,251,728 B | 1,048,576 B | 1,120,656 → 196,608 B |
| 28 × 120 KiB, 2 MiB budget | 2,368,832 B | 2,097,152 B | 1,344 → 1,344 B |
| 5,000 × 900 B, 2 MiB budget | 2,392,064 B | 2,097,152 B | 196,608 → 196,608 B |

Reported data/run logical bytes did not change in any spilling
shape. Cap-aware growth spilled earlier (19,418→18,514 records
in the first case) and the mixed shape's five-run combined
median was slower, so hold cap-aware growth. Index trimming alone
does not change the spill trigger or ordering; MA4000 qualifies
only that narrow change. No device IOPS or peak heap claim.
