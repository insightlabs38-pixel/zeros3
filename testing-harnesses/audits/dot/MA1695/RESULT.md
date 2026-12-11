# MA1695 | Isolate history enumeration from whole-GC timing

Follow-up to MA1692 with the 1,536 current / 6,144 historical fixture and already-direct current-root path in both arms. Measure only the historical enumeration phase as well as the complete verified dry run. Use normal Go GC or disable automatic Go GC for the bounded measured call, restoring it after each sample. All 40 reports and 80 signed survivor checks match; no change to production behavior.

| GC mode | History phase median wall | Whole median CPU | Whole median GC cycles |
|---|---:|---:|---:|
| Normal GC | 6.26 → 5.39 ms | 33.25 → 37.07 ms | 4 → 5 |
| Disabled during call | 1.68 → 1.56 ms | 20.61 → 18.71 ms | 0 → 0 |

The direct history phase itself was faster with either setting, but whole-process CPU under normal Go GC still regressed about 11%, despite 6% lower allocated bytes. Collection timing is associated with the reversal; this test does not prove the full causal mechanism. Do not include direct history in the clean current-root patch. Hold until a normal-GC layout can repeat the memory result without the CPU cost.
