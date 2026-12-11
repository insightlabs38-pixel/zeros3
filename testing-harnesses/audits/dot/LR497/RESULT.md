# LR497: cheap cold fill explains the headline heat-transfer gain

Capture every new pack's cost, old-ID score, projected digest score, and three held-out covered-byte counts from exact signed archive replays with and without the application chunk cache. Native proof and stored-byte checks passed. Subsequent ranking can be rerun from the [captured facts](focused.log) without another signed replay.

| Control | Surviving IDs only | Old IDs + cheap cold fill | Top 256 digests |
|---|---:|---:|---:|
| nginx+jq, normal cache, stable, 2 MiB | 58.53% / 1.299 MiB | 75.44% / 1.658 MiB | 75.44% / 1.658 MiB |
| nginx+jq, normal cache, shifted, 2 MiB | 52.58% / 1.299 MiB | 71.68% / 1.658 MiB | 71.68% / 1.658 MiB |
| curl, normal cache, stable, 4 MiB | 65.85% / 3.960 MiB | 65.85% / 3.960 MiB | 64.56% / 3.842 MiB |
| nginx+jq, cache off, shifted, 2 MiB | 62.35% / 1.299 MiB | 81.84% / 1.658 MiB | 81.84% / 1.658 MiB |

Percent is covered application packed-read bytes; the second figure is occupied pack-file bytes. The strongest earlier normal-cache nginx+jq result came from filling spare capacity, not uniquely better prediction. In a separate cache-off shifted lane, plain size-first beat both old fill and digest256. More digest history can hurt on shifts. No persistence or caching patch selected. Preserve the [complete comparison](comparison.log), including random, actual-occupancy-capped, and hindsight baselines, for future reanalysis.
