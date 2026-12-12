# MA2180: Separate fresh pricing reuse from already-held and no-cache paths

Repeat MA2178 on older public curl and nginx source releases, while retaining original chunks or reclaiming them through real maintenance. Clone the same starting store in every arm. A third case disables the plan cache on the reclaimed store. All 84 native dry plans match exactly, including selected changes, pricing states and read-cost summaries.

| Input | Feature-pass prices | Direct prices stock → candidate | Reused fresh prices |
| --- | ---: | ---: | ---: |
| Curl, reclaimed, empty cache | 8 | 8 → 0 | 8 |
| Nginx, reclaimed, empty cache | 7 | 7 → 0 | 7 |
| Both, original chunks retained | 0 | 0 → 0 | 0 |
| Curl, reclaimed, cache off | 0 | 8 → 8 | 0 |
| Nginx, reclaimed, cache off | 0 | 7 → 7 | 0 |

The operation count confirms the intended scope on both new fixtures. Median wall improves in the reclaimed curl lane (0.882×) but also moves in its unchanged controls, so do not attribute the whole timing gain to the patch in this holdout. Nginx timings are essentially flat despite the exact removal of redundant calls. This qualifies the behavior boundary and keeps MA2178's performance estimate corpus-specific. Reproduce using MA2178's test generator on pristine DF81.
