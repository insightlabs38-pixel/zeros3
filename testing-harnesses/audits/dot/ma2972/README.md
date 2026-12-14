# MA2972 · Subtotal reuse saves allocation; hold the broad speed claim

Native integrated DF92/93, full global and prefix stats, five
balanced interleaved pairs per arm against stock and an exact
A/A arm. All 360 signed responses, entire stats reports and
physical group trees matched. This reuses one deciding record
size across categories, not a cached physical inventory.

| Native inventory | Vector allocation | Vector CPU / wall | A/A CPU / wall |
|---|---:|---:|---:|
| Grouped dense | 0.969× | 0.917× / 0.926× | 1.112× / 1.070× |
| Grouped live/orphan | 0.969× | 1.005× / 0.992× | 0.973× / 1.002× |
| Converted legacy | 0.903× | 0.938× / 0.963× | 1.049× / 1.047× |

The vector saved cumulative allocation in every pair. The
dense and legacy timings suggest a useful case, but mixed CPU
was flat and the placebo moved materially. Combining the
one-lookup change did not strengthen the broad case. The
vector also retains eight bytes per listed record until the
report finishes. Preserve the native implementation as a
candidate and require larger real grouped/legacy holdouts
and live-memory accounting before changing the default.

Model comparison: [LR829](../lr829/README.md). Do not reuse
earlier ratios or claim portable file metadata avoids fresh
verification. Reproduce with `bash ma2972/run.sh`.
