# MA4716 complete: direct metadata lookup on a wide physical pack locator

The same actual kept cold metadata pack IDs matched the binary full
index sweep normally and under race. The pack was built through
the exact DF121/122 engine; 65,536 physical raw records plus live
inline metadata yielded these two steady resident-index shapes.

| Live manifests / primary digests | Median wall for 16 classifications: stock / direct / stock |
| --- | ---: |
| 1 / 65,538 | 41.09 ms / 0.010 ms / 49.69 ms |
| 1,025 / 68,610 | 41.43 ms / 1.08 ms / 41.26 ms |

Race tests also classified the same metadata and ran faster than both
controls in these fixtures. Allocations per 16 classifications fell
10,240→4,096 bytes. Extreme ratios are kernel-only sparse cases.
Do not extrapolate to whole offload, device I/O, or metadata-dense
locators. [MA4720](../ma4720/PLAN.md) independently forces a persisted
locator and compares direct, batched and full primary scan on the
same physical shape before choosing a conditional policy.
