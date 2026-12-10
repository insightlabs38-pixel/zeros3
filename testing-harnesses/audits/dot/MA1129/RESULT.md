# MA1129: scoped root charging restores reuse at the same 4 MiB cap

**PROMISING under the calibrated native workload.** Same real manifest-backed auxiliary roots and six structured source files on integrated DF67/68, same 4 MiB cap/FIFO and already enabled wrapper plus typed-recipe stack. Four rotated comparisons enable only a conservative owned-capacity charge for large validated single-descriptor roots instead of the 6× wire heuristic. Every other root uses stock charging. Both normal and race verified 3,240 exact signed 4 KiB ranges plus deep Verify, with no fallback.

| Competing roots | Root hits before → after | Typed hits in each family | Allocated bytes after / before (ordinary rounds) |
|---:|---:|---:|---:|
| 8 | 16 → 16 / 24 | 24 → 24 / 27 | 0.981–1.005× |
| 12 | 0 → 24 / 36 | 18 → 24 / 27 | 0.738–0.750× |
| 16 | 0 → 32 / 48 | 18 → 24 / 27 | 0.753–0.762× |

Each calibrated root charged 8,804 B instead of 27,530 B. At sixteen the same-cap mix finished at 4,019,848 charged bytes with all sixteen roots resident, versus 4,180,022 with only eleven at the end. Roles and signed hit counts were exact under race; allocation direction remained favorable at 12/16, and the eight-root race cases ranged 0.985–1.05×. Do not infer throughput from the noisy CPU measurements.

Sixteen-root ordinary median incremental post-GC process heap was 8.070→8.103 MB under this protocol; race heap samples were noisier. This is not whole-process RSS, a cache-only memory estimate, or a strict memory guarantee. Native signed pressure covers the 128-reference auxiliary shape. LR423 and MA1130 separately check the broader eligible shape's parsed margin and the independent zero-fuzz patch; do not promote a default from this experiment.
