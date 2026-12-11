# MA1291: persisted history projection separates scans from output

Same DF69/70 engine, exact reference planner, streaming full decoder,
and streaming validated projection from persisted history. The
projection consumes every encoded field but does not materialize
unselected versions. A nonascending sequence uses the old decoder.
240 interleaved cells had identical plans and serialized frames.

| Persisted lane | Stock / full-row streaming / projection bytes per plan | Median ms |
|---|---:|---:|
| 512 keys, select 1,024 of 1,536 | 1,195,932 / 1,043,506 / 777,122 | 0.871 / 0.707 / 0.457 |
| 512 keys, select none of 1,536 | 697,642 / 545,214 / 16,826 | 0.734 / 0.816 / 0.092 |
| 56 keys, select 1,064 of 1,120 | 922,332 / 886,576 / 1,099,716 | 0.637 / 0.581 / 0.710 |
| 56 keys, select none of 1,120 | 407,146 / 387,518 / 2,234 | 0.369 / 0.339 / 0.040 |

Wide selected and both no-op scans benefit, while deep dense selection
regresses: the prototype allocates per-key result slices before
appending to the global plan. Live overlays and point lookups do not use
the persisted projection. This prototype is not ready for a default.
Next remove the intermediate result slices without removing validation
or exposing a partly decoded row on fallback/error.
