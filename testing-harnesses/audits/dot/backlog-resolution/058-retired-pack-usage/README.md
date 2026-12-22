# 058: DF49-I2, exact incremental pack usage after retirement

Pristine DF135 source 6a8f18084021014b79f5b379c56c77554baa746e (engine 09f279f0e8ef237400e423185b922abaf96ff9e2). [DF49's original backlog](https://github.com/insightlabs38-pixel/zeros3/blob/6a8f18084021014b79f5b379c56c77554baa746e/testing-harnesses/deep-frontier/DF49/IDEAS.md) identifies incremental usage across retirement as I2. Current usageDelta recomputes the entire primary walk whenever pack retirement changes the gone bitset, despite retaining the previous exact count and immutable locator snapshot.

Reuse complete index membership from the existing checked pack read in the maintenance condemn walk. Keep bounded digest-only scratch for resident prior locator levels, keyed by tier/pack identity. At the next usage computation a newly retired pack contributes that membership to the existing redo set. Liveness flips and newly published levels use the original logic. Unknown or incomplete retirement evidence, resurrected ordinals, prior persisted locator levels, table identity change, new persisted levels, large redo sets and graph rebuilds all retain the conservative full-walk fallback. No new file reads, no new serialized metadata or proof changes. This is a planning cache, not authorization to delete; existing independent carry/condemn/verify/pin and durable retirement contracts remain unchanged. The extra capture and usage cache are maintained under the same existing maintenance mutex.

## Controlled native locator/graph measurement

One ordinary retired pack of 128 records with pre-existing alternate copies, actual native in-memory locator and live-graph structures, full independent usage oracle each trial. Missing membership must refuse incremental update. Twelve rotated trials with exact per-pack counts, including live/dead rows. Initial candidate timed; final refinement avoids allocating retirement evidence where persisted old levels would force a fallback anyway, outside the timed usageDelta operation.

| Native resident records | Full count median | Membership delta median |
|---:|---:|---:|
| 10,000 | 0.707 ms | 0.225 ms |
| 100,000 | 18.638 ms | 0.172 ms |
| 1,000,000 | 699.667 ms | 0.342 ms |

This isolates the usage-count path for a small retirement, not total maintenance time. Real gains depend on membership size, prior locator representation and graph flips; large/persisted cases can still fall back. No claim about deletion semantics, physical I/O or complete pass throughput.

## Actual native lifecycle

An ordinary store creates/seals four object cohorts, prunes one, runs native maintenance with verified carry/retirement, then advances the graph. In both normal and outer-retire modes, exactly one pack retires, its membership is captured, the next mark is delta, and the next usage count is incremental and agrees with the existing full independent oracle. Deep verification passes. Existing graph model, transient roots, flips and concurrent-writer checks: initial 5/5 each mode; final 3/3 each mode (real retirement, flips and concurrent writers), no skips. No full gates or new race claim.

Exact separate apply/check and byte comparison of engine and focused native test passed. Engine 485a404a9b5c25d46b777074f14a6ba196cfa543, test e50164473369cc2e66a755ba4bc3d2c5635d2d4a, patch SHA256 51bbd0b2739a7ec610f8da15b5e59565fdcf4dc1f8c7cf86f0dbbedc54519ce9, Go 1.27.0 linux/amd64. Accept independently. Persisted-old locator ownership is a separate question, not a shortcut to relax verification. No cumulative work.
