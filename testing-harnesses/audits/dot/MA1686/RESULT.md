# MA1686 | Build current root steps from the pinned namespace view

DF77/78. When no online mark or locality observer is present, append current root steps directly from an exact pinned namespace view instead of allocating an intermediate namespaceObject list. Read the bucket count hint and view under the same lock. Keep the per-row decode, issue handling and scan order. Observed or online scans keep the incumbent path.

| Fixture | Allocated B, stock → direct | Median CPU | Median wall |
|---|---:|---:|---:|
| 6,144 current roots | 10,765,376 → 9,733,624 | 20.64 → 17.15 ms | 13.11 → 10.83 ms |
| 1,024 current + 2,048 history roots | 6,594,024 → 6,504,000 | 12.54 → 12.13 ms | 8.04 → 7.87 ms |

All 28 full dry reports and 56 signed survivor checks match. This removes about 9.6% allocated bytes on the current-root-heavy fixture, but substantially less when history dominates. MA1692 tests the analogous history stream independently. No format change or deployment claim.
