# LR557 | Epoch packing adds opens only under a constrained descriptor cache

Use LR555's actual six-cycle end state. Compare mixed (three final packs) and epoch+family (seven) using cache limits of two descriptors versus the real DF77/78 default of 256. All last-epoch 434 independently signed responses matched in each cell, with byte checks at each preceding phase as well. The timed counts exclude the first warm-up replay.

| Layout | Descriptor cap 2: extra pack opens over six replays | Cap 256 |
|---|---:|---:|
| Period mixed | 0 | 0 |
| Epoch and family | 25 | 0 |

Total measured warm wall for six replays ranged 33.7–35.8 ms with no consistent winner. Higher physical pack count creates descriptor pressure when the working set is cramped; this small warm fixture does not demonstrate a user-visible slowdown at the default cap. Neither host read traffic nor cache misses imply device-level behavior beyond the measured scope.
