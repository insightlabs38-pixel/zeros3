# MA1028: budgeted raw-block selection beats a blanket guard in two cohorts

Across 4,320 exact signed ranges and 30 whole restores, the prototype picked existing raw encodings only at matching frame edges, under a modeled whole-closure budget. The tail scoring grid was independent of the measured random signed offsets. Physically archived/reopened pairs and A/A matched on output.

| Native 2% budget arm | Raw substitutions | Extra ext4 pack space | 4 KiB p95 local pack ReadAt bytes |
| --- | ---: | ---: | ---: |
| jq | 3 | +1.94% | 558,446 → 454,346 (−18.6%) |
| nginx | 1 | +1.80% | 1,130,739 → 978,858 (−13.4%) |

A 5% budget added more space and hardly improved the 4 KiB tail beyond 2%. Ordinary storage offered the lower-latency/larger-space bound, but its unrepresented nginx path bypassed the instrumented ReadAt, so zero counted bytes is not zero I/O. Timings were variable; no portable latency conclusion. Keep the prototype audit-only, no format/default change. MA1030 checks independent transitions and captures selector cost.
