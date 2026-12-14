# MA2990 · Physical manifest order targets real descriptor churn

At 8,192 objects, compare insertion clustered by key versus
deterministically interleaved, with fresh verified signed
reachability reads. All 64 timed responses and existing
layout, damage and concurrent oracles matched. Initial
separate counted passes instrumented actual pack handle opens,
not just intended task grouping.

| Fixture | Current → offset-sorted opens | Offset CPU / elapsed | A/A CPU / elapsed |
|---|---:|---:|---:|
| Clustered | 128 → 128 | 1.027× / 1.077× | 0.979× / 0.982× |
| Interleaved | 7,204 → 126 | 0.578× / 0.687× | 1.079× / 1.084× |

Interleaved offset CPU was lower in 7/8, elapsed 6/8, allocated
bytes 23% lower in all eight. Stable pack-only grouping also
reduced opens to 128, but CPU was 0.721×. Clustered grouping
offered no benefit. Hold global ordering; a bounded locality
probe needs to keep the original route for clustered data.
All extra scheduling lookups are hints; the actual read still
resolves and verifies bytes normally.
