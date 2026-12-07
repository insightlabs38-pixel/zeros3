# MA548: isolated hard replay kept as a scope-only 1 KiB optimization

Candidate 84266b0b180539f27ae327976ab604ba205c81942e8e8231a33e2bf057e45af6 over MA524. It preserves the same global worker token and ordered write, while not cloning inputs to a hard replay that cannot overlap another request-local job. Native exactness: **34,560 ranges** across five files and four lengths in six matched/alias processes, plus unchanged 17 producer witnesses, tested barrier cases and ordinary parallel replay.

| 1 KiB input | Allocated B/op old → variant | CPU versus identical-base alias |
| --- | ---: | ---: |
| Brotli | 344,697 → 337,910 (−2.0%) | 0.974× / 1.038× |
| Brotli q6 | 1,402,617 → 1,395,973 (−0.5%) | 0.888× / 0.916× |
| LZ4 | 280,199 → 271,142 (−3.2%) | 0.864× / 0.978× |

This confirms the modeled absolute 6–9 KiB clone window, not a large relative gain or broadly repeatable speedup. Ordinary controls show negligible allocation effect. Retain timing noise elsewhere (one unrelated 4 KiB Snappy pair 1.95× versus alias, other 0.95×). No changed defaults or selected patch for this limited optional path; retain tested code for reuse if wider evidence establishes payoff.
