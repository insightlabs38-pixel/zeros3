# MA1574: whole-read-only prefetch ablation

Same two cold repacks and four release holdout bodies as MA1572.
Two interleaved width pairs, three prefetch arms with 64 MiB
memory-cache budget, 48 exact signed whole-object responses.
Each arm reopens the memory cache before the four-object sequence.
Modes: 0 incumbent, 1 no manifest prefetch, 2 skip computing
unused sidecar geometry on records covered completely.

| 16 KiB / 64 KiB | CPU ratios by pair | Response wall ratios |
|---|---|---|
| Incumbent | .976 / .941 | .823 / .789 |
| No prefetch | 1.110 / 1.084 | .912 / .904 |
| Skip unused geometry | .973 / .972 | .812 / .818 |

The prior 3–4x CPU outlier did not recur in the incumbent arm, so
this run cannot attribute it to prefetch. Remote bytes for each
four-object sequence still rose 2.8% at 16 KiB. Disabling prefetch
increased GETs (and eliminated waiters) rather than clearing a
reproducible tail. Pack record trace times are not total decode CPU
on the full run path, so they are not used to explain the outlier.
The geometry guard was already independently qualified in MA1552.
No new patch or policy from this ablation.
