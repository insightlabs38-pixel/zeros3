# 055: Git resolution frame lifetime (held)

Revisit MA42-IDEA-01 independently against DF135/rolling30 source for a controlled ordinary Git pack resolver lane. [Go's documented slice liveness behavior](https://go.dev/blog/generic-slice-functions) motivates clearing completed pointer-bearing stack slots, but not a presumption of meaningful runtime improvement. The simple candidate clears each completed DFS frame before shortening the slice. It does not change parsing, hashes, base ordering, depth, limits, or any encoded bytes.

Two normal Git-generated corpora: 28 iterations of two files (seeded versioned text, exact commit-time receipt and generation script); and public hiredis history at 19a4db2a35f566e1d3f515b11d031020e090bd2f, depth 300 as fetched with Git 2.56.1. Both originals independently passed git verify-pack. Twelve paired calls per lane/GC; exact object ID, resolved sizes, depths and base/type identity digest agrees throughout. Sampled heap peak is approximate (2ms in-process samples, not RSS); same sampler on both arms.

| GOGC | Corpus | sampled peak delta bytes, stock → candidate | resolve ms |
|---|---|---:|---:|
| 25 | generated | 55,865,052 → 55,836,832 | 101.12 → 101.50 |
| 25 | hiredis | 2,543,508 → 2,321,780 | 61.35 → 66.58 |
| 100 | generated | 62,535,940 → 67,730,092 | 92.24 → 95.44 |
| 100 | hiredis | 3,862,960 → 3,481,768 | 55.70 → 57.65 |

Allocation bytes essentially unchanged, a modest sampled peak signal in hiredis but slower time, and no meaningful benefit on larger generated chains. Keep exact candidate and results, do not promote a native patch from mixed evidence. Future only if actual branching large-object profiles show retained old frame payloads materially dominate resident heap rather than currently needed parents. No cumulative work.
