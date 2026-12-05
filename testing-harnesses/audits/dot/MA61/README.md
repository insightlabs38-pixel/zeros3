# MA61: Exact solver contraction and exhaustive-search storage

**Verdict: EFFECTIVE.** Tested exact closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 92,695–93,017. Kept stock search order, constraints and format. The changes are solver scratch layout, not a new algorithm or a wider optimizer work cap.

## Contraction and expansion

The solver reused one active edge array, retained only destination/parent links for recovery, and expanded the ordered selection in place. All 264 independent brute-force graphs and 14 larger shape controls matched minimum costs, reachability, stock ordered edge IDs and unchanged inputs. This includes negative weights, ties, parallel edges and nested cycles.

| Kernel, four matched pairs | Stock → candidate time | Allocated/op |
| --- | ---: | ---: |
| Sparse nested, 224 vertices | 1.46 → 1.12 ms | 4.53 → 2.64 MB |
| Dense nested, 112 vertices | 11.68 → 5.92 ms | 30.72 → 15.88 MB |
| Acyclic, 224 vertices | 8.8 → 8.5 µs | 37.9 → 37.9 kB |

The actual text and size ladder contracted in 96/96 and 128/128 parts, but the deepest had only 4 levels. The grouped release-derived store contracted in 1/513 parts. The dense nested reduction does not describe all native plans.

## Scope-local oracle and callsite assembly

Local snapshots avoid copying selections from unrelated partitions; already-fixed current choices do not add recursion levels. The wide-graph/tiny-part kernel allocated 131.1 kB → 296 B; the mostly-fixed tail fell from 7.72 to 0.49 ms. Ordered choices, exact optimum and state-transition receipts matched. A native scoped run caught an early wrong-dimension prototype that the contiguous tests did not; only the corrected local ordinal path was retained.

Typed edge work at the callsite was preserved independently, not selected. Its 2,048-node/13-alternative case allocated 7.24 → 6.17 MB. The optional exact-bit duplicate ablation is separate (5.03 MB in that case). Never drop merely heavier parallel edges for exactness: a control with different original costs ties after floating-point subtraction, and stock keeps the earlier edge identity.

## Native prepared solver

| Store | Solver generation median | Allocated per solve | Paired time ratio, range |
| --- | ---: | ---: | ---: |
| text-wide | 1.33 → 1.04 ms | 1409.6 → 1211.5 kB | 0.81× (0.66–0.89) |
| ladder-wide | 1.62 → 1.50 ms | 1985.5 → 1712.0 kB | 0.93× (0.90–0.94) |
| group-true | 0.48 → 0.42 ms | 1372.9 → 1366.5 kB | 0.92× (0.89–0.95) |

These runs time solving an already prepared graph, not complete optimization or object reads. Full native scoped and unscoped selections matched; an actual apply published the same 15 records, and verification plus ranged/whole reads remained exact after restart. Focused original tests, race checks, vet and standalone build passed.

See [selected patch](patches/selected.patch), [method](METHOD.md), [reproduction](REPRODUCE.md) and [handoff](NEXT.md). No production branch changes.
