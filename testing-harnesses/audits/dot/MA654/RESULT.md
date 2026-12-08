# MA654: worker-local scratch lowers actual remote verification allocation

**Strong native allocation result; clean patch qualifying.** Independent MA653 reader-only baseline versus per-worker scan scratch; each control/check still independently streams and verifies every remote pack. 180 native proof checks in 8/24/64 pack fixtures across two CPU affinities and base/A/A/reuse. Identical payloads, 8/24/64 GETs and 8.69/25.56/66.78 MB exact remote bytes per respective shape. The buffer is reused only in the nil-callback pack proof, after its former pack handle has closed.

| Packs | Rewarmed control allocated bytes | Worker reuse |
|---:|---:|---:|
| 8 | 12.19–12.25 MB | 4.93–4.94 MB |
| 24 | 36.32–37.92 MB | 9.68–9.93 MB |
| 64 | 104.46–108.34 MB | 28.75–29.29 MB |

First proof at 64 packs dropped from 287–293 MB to 212 MB. Post-check heap is not a peak RSS receipt and was mixed (e.g. +4–8 MB on rewarmed 64-pack comparisons). In 64-pack rewarmed trials medians 189–200 ms → 164–188 ms, but 24-pack pin-0 timing overlapped A/A; no general wall-time claim. Larger remote caches and identical transfer count make this meaningful memory traffic relief, not reduced verification. No global pool or new configuration. Clean candidate applies over **MA653 regenerated independent source**; active DF56 remains untouched.
