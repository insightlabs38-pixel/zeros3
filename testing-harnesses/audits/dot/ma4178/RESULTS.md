# MA4178: bounded sparse Zstd heads preserve exact dense fallback

Scope is the already-qualified bounded ring/history control, plus tiny/short
head tables only when complete decoded span is known and sparse storage is
at most half the dense head storage. 1-probe stress migrated to dense on
eight eligible genuine writer frame classes, preserving original compressed
output. The 16- and 32-probe arms did not need fallback in this panel.

| Genuine replay | Bounded dense → sparse16, cURL / nginx |
|---|---|
| Short | 17.83→3.15 MB / 17.93→3.25 MB |
| Multi-block | 20.73→12.34 MB / 20.64→12.25 MB |
| Concatenated | 83.24→68.56 MB / 80.97→66.29 MB |
| Long | unchanged / unchanged |

Medians across four rotated ordinary rounds. Short and multi-block wall
time often improved here, concatenated timing did not; no release or
absolute p95 claim. The forced fallback may allocate a temporary sparse
table plus dense table, as expected; these measurements are allocations,
not peak retained memory. Explicit/no-model still controls. Two genuine
native restart witnesses (33 ranges) check translated and raw paths.
[MA4194](../ma4194/PLAN.md) packages the single pristine producer
qualification without an experimental runtime switch.

All round-zero matched frame geometries and fallback counts agree ordinary/race.
