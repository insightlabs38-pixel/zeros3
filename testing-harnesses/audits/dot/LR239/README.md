# LR239: exact components confirm the retained-recipe pricing gap

On the same real three-family scratch stores (MA449 DF49 overlay), price the same retained compiled body twice: generic fallback with new compiled generation disabled, and native frame profiling enabled. Neither graph generates candidates or applies changes. Independently replay and count the complete verified component bytes for the same requested 4 KiB offsets after native timings. Include the root and program components as well as basis data. No body geometry or authority policy changes between estimates.

| Original pair / basis | Generic p95 component count | Profiled and independently counted p95 | Generic → actual p95 component bytes |
|---|---:|---:|---:|
| Lua / 32 KiB | 2 | 8 | 65,536 → 200,036 |
| nginx / CDC | 2 | 8 | 187,153 → 637,114 |
| nginx / 8 KiB | 2 | 16 | 16,384 → 142,349 |
| zlib / 32 KiB | 2 | 15 | 65,536 → 535,221 |
| zlib / 8 KiB | 2 | 40 | 40,220 → 349,032 |

The existing exact profile matched both independently measured p95 summaries in **all 27** cold cases. It still does not make modeled time ground truth: on zlib 32 KiB, profile-p95 ~14.6 ms versus ~7.8 ms measured locally. Geometry and CPU coefficients are distinct. The generic model drops major real dependencies, while enabling the existing frame profile makes structural work exact on these inputs. Preserve the existing flow for generating new candidates; separately test whether selecting under a hard read budget should use the retained profile even when generation is off. Time spent profiling matters, and the fixed CPU coefficient needs subsequent held-out calibration if it affects recommendations.

Reproduce on MA449 DF49 overlay with LR234/LR236 fixtures and original release archives. Add this test and run `LR222_INPUT=… LR236_INPUT=… go test -count=1 -run '^TestLR239NativeRangeCostProfile$' -v`. No production change.
