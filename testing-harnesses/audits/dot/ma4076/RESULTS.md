# MA4076: default-plan Pythia sample expands on disk after reclaim

Native DF110/111 on actual ext4, three genuine sequences each with
three versions of a minimal Safetensors object. The checker verified
54 signed current and 162 direct whole/range replies per ordinary
and race pass, reopened and deep verified. Initial data slices and
advertised dtypes match their immutable public source receipts.

| Sample family | CDC retained | Default serving | Default with ZN7 disabled | Applied plans |
|---|---:|---:|---:|---:|
| SmolLM2 BF16 | 1,892,352 B | 1,892,352 B | 1,892,352 B | 0 |
| Pythia F32 | 1,445,888 B | 2,076,672 B | 2,076,672 B | 2 |
| OLMo base F32 | 2,265,088 B | 2,265,088 B | 2,265,088 B | 0 |

Pythia used **630,784 B more** (+43.6%) and retained seven
regular files rather than four after real GC/repack/compaction. The
equal response with ZN7 disabled and zero offered ZN7 options show
this increase is **not** attributable to ZN7. These wrappers were
roughly 768 KiB and fall below the pristine `zn7MinObject` gate
(1 MiB), so this experiment makes no adoption claim for eligible
checkpoint sizes. Planning objectives, applied kind and file-level
accounting need attribution before calling this a planner bug.
MA4104 follows the physical/projection dimensions; a larger,
[row-preserving native ZN7 holdout](../ma4106/PLAN.md) is queued.
