# MA4048: private CLR row-index arrays avoid 29.74 MB of copies

The compilation-only retry MA4062 removed a stale test import, not
the candidate code. Three focused and three race groups passed.
Four index shapes and all K0 settings retained exact class bytes,
ordinals, duplicate semantics, remainder and borrowed ownership.
The 2,472 real Roslyn components and replay bytes/work matched.

| Arm, five rotated ordinary rounds | Median allocation | Median elapsed | Paired elapsed wins |
|---|---:|---:|---:|
| Stock | 266,131,880 B | 0.977 s | — |
| Reuse sorted permutation | 266,131,880 B | 0.853 s | 3/5 |
| Adopt private row arrays | 236,388,936 B | 0.964 s | 2/5 |
| Both | 236,388,936 B | 1.080 s | 2/5 |

Select ownership (11.18% less allocated) for clean independent
qualification in MA4080. No repeatable elapsed benefit. Hold
permutation reuse because it saves no bytes here and adding
it to ownership does not improve the measured result.
