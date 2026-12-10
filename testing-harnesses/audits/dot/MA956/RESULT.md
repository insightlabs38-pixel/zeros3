# MA956: avoid speculative reads before the beginning of a wide ZIP range

Every arm used the same terminal STORED cap. Compare the old prefill start with the exact start inside a clipped leading STORED entry; independently evaluate changing how many bytes count against the batch budget. Verified piece cache was cleared per timed request and all canonical pieces were confirmed packed. All 960 timed signed responses and six whole native replays were exact.

| Wide leading STORED tail crossing | Canonical bytes/request | Local pack bytes/request | Local pack reads/request | Allocated bytes ratio | Wall ratio |
|---|---:|---:|---:|---:|---:|
| start offset | 6,244,304 → 332,288 | 6,063,673 → 213,405 | 98 → 5 | 0.769 | 0.643 |
| start and clipped budget | 6,244,304 → 332,288 | 6,063,673 → 213,405 | 98 → 5 | 0.771 | 0.688 |

The start offset alone removed 96.5% of returned pack bytes (6.06 MB → 0.21 MB) and cut calls 98→5 on this wide signed crossing. The DEFLATE-first control kept the same pack counts. Changing batch byte accounting provided no extra I/O benefit here and is not a recommendation. The isolated front-offset candidate is moving to MA965 portable/race qualification; the measured path is rare and the timing is not a general ZIP speedup or cold-disk result.
