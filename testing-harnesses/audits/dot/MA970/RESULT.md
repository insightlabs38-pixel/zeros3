# MA970: skipping split SQLite page assembly saves one page, not much end-to-end

For a split page only, and only when the range starts after its four-byte head, write directly from the authenticated body. Keep the independent length and derived-head checks; head crossings still use one incumbent writer call. Two real SQLite fixtures produced 1,600 exact native timed ranges and four exact whole replays.

| Fixture | Lane | Mean allocation per request (median round) | Wall ratio |
|---|---|---:|---:|
| dense-512 | full-control | 341,768 → 341,768 | 0.971 |
| dense-512 | split-body | 342,216 → 341,704 | 1.287 |
| dense-512 | split-cross-head | 342,200 → 342,200 | 1.024 |
| dense-512 | split-tail | 342,120 → 341,608 | 0.991 |
| dense-512 | wide-control | 750,376 → 750,376 | 1.033 |
| overflow-4096 | full-control | 287,928 → 287,928 | 1.079 |
| overflow-4096 | split-body | 291,256 → 287,160 | 0.972 |
| overflow-4096 | split-cross-head | 291,240 → 291,240 | 0.989 |
| overflow-4096 | split-tail | 291,160 → 287,064 | 0.963 |
| overflow-4096 | wide-control | 530,376 → 530,376 | 0.884 |

The direct body version saves exactly 512 or 4,096 allocated bytes on the selected page lanes. The fixed staging allocation is far larger, so whole-range memory benefit is at most 1.4% here; miscellaneous latency controls are noisy. Do not change the default independently. A useful next check would measure the remaining allocation savings after short response staging is smaller (MA971), without weakening head or body validation.
