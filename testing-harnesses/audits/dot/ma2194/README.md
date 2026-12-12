# MA2194: Do overlapping signed reads duplicate verified index loads?

Pinned DF81, small real offloaded-pack indexes, zero remote-page GET bytes. Seven paired repetitions of eight waves per lane: 4,704 signed 4 KiB responses, all exact. An index-only reset before each wave exposes cold parsed indexes while preserving warm remote pages. No injected disk delay. Record local stub opens, successful parses, index bytes returned, joined waits, and wave completion wall time.

| Keys | Clients | Total opens stock / single-flight | Median index bytes / wall (candidate divided by stock) |
|---|---:|---:|---:|
| same | 1 | 56 / 56 | 1.000 / 0.921 |
| same | 4 | 68 / 56 | 0.807 / 0.930 |
| same | 16 | 64 / 56 | 0.925 / 1.049 |
| spread | 1 | 56 / 56 | 1.000 / 1.157 |
| spread | 4 | 176 / 168 | 0.974 / 0.809 |
| spread | 16 | 178 / 168 | 0.955 / 0.951 |

Metadata I/O duplicated occasionally, but differences in wall time are mixed, including in one-client controls where there were no joins. Do not promote the prototypes. Keep larger actual-index tests as the next discriminator rather than injecting slow storage to manufacture a win.
