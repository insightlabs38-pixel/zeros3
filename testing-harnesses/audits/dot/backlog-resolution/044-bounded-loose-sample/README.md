# Bounded native loose-cohort compression sampling (DF126 follow-through)

Pinned DF127 `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. Current maintenance pricing copies every loose candidate into parallel size/digest arrays, then allocates a full prefix-end array, despite reading at most 16 deterministic strata. This candidate passes the existing ordered loose candidates directly, sums their sizes and walks the 16 increasing byte midpoints once, keeping only fixed selected indices. The original interleaved stratum visitation, duplicate skip, existing read byte budget, verified CAS input and same compressor and fallback stay intact. No change to classification, rent, packing decision or durability semantics.

Native sample-index oracle uses equal/irregular/giant-tail/alternating tiny sizes at 0,1,2,16,17,1,024 and 100,000 entries; exact old binary search selection and total match. Actual local CAS records with compressible and random inputs, reused as logical candidate-vector entries for large geometry (not a claimed million physical-file store), yield exactly the same native sampling result for 64,1,024,100,000 entries. Three rotated actual native sample calls under identical fixture:

| candidate entries | stock median ns/op | bounded median ns/op | stock allocated B/op | bounded B/op |
|---|---:|---:|---:|---:|
| 64 | 699,618 | 721,777 | 292,780 | 289,863 |
| 10,000 | 1,407,077 | 962,073 | 949,541 | 454,336 |
| 100,000 | 2,870,917 | 1,257,588 | 5,275,520 | 454,738 |
| 1,000,000 | 30,427,760 | 10,761,121 | 48,593,888 | 499,420 |

The allocation benefit scales with the logical candidate vector; the underlying sample compression and CAS fetch still allocate. Small timing is essentially stock, million-entry timing varies, and this is not a whole-maintenance speedup or actual million-file IO result. The independent native patch retains comparator and exact native outcome tests; raw logs and replay identity provided. **Accepted.** Exact independent replay engine Git blob `effd41b5b4b3c7e9623fcd17728f2c6a41cf24f9`. Eight ordinary and eight outer-retire native focused cases passed: new selection/native tests, DF101 and DF125 loose packing, DF116 compression economics and DF126 mixed/probe/backlog checks. No existing test was relaxed. No format change or new policy.
