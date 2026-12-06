# LR93: smaller exact COVER counters, not approximate training by default

At budgets above 32 KiB, the two dense COVER tables total 16 MiB.
The selected seven-line dispatch uses 8-bit document frequency for
up to 255 records, keeping the original 16-bit sample/segment table.
It saves exactly 4 MiB of fixed trainer allocation. Shared generic
code keeps the selection algorithm, tie ordering and all output
unchanged. Smaller budgets and >255 records keep the existing width.

| Native selector | Base allocated | Selected | Paired elapsed |
|---|---:|---:|---:|
| Held real logs | 27.26 MB | 23.10 MB | 0.832× |
| Held ELF / SQLite | 32.01 MB | 28.39 MB | 0.985× |

Eight paired native selections per case. Read these as selector
workspace results, not end-to-end compaction, disk or peak RSS.
All four train/held pack pairs were byte-identical and verified.

Exact compact8+overflow spent half the two tables but took 1.34×
and 1.67× in two repeat-heavy stress lanes. Exact sparse maps cut
low-occupancy memory but held binary training took ~11.5×. Both
preserved dictionary bytes. Neither was selected.

Four positional/content-hash sampling arms had mixed held storage
changes. The best isolated results were −0.66% for held logs and
−0.36% for held binary, in different arms; no general evidence to
change training. Offering extra 8/16 KiB suffixes exposed a stronger
problem: a 16 KiB choice grew the same held-log training pack from
56,366 to 68,733 bytes. It helped a separate dev holdout but did not
justify changing default ranking. MA156 will directly test how the
current estimator prices real packed bytes.
