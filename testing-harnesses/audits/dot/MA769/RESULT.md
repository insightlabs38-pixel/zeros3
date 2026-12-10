# MA769: Explicit leaf-row ownership in page decode — HOLD

Control: exact [MA764](../MA764/RESULT.md) on closed DF63, including reusable raw-page scratch and digest-only snapshot scans. One leaf slab kept object pointers distinct and stable after clearing the raw input. Compare nine interleaved trials per native shape.

| Shape | Mode | CPU | Allocated bytes | Allocation count |
|---|---|---:|---:|---:|
| Paged snapshot scan | object slab | 0.974 | 1.007 | 0.863 |
| Exact checkpoint archive verification | object slab | 0.912 | 1.013 | 0.806 |
| Exact checkpoint archive verification | stack comparator only | 0.980 | 1.000 | 1.000 |
| Exact checkpoint archive verification | both | 0.921 | 1.013 | 0.806 |
| Legacy snapshot scan | object slab | 1.005 | 1.000 | 1.000 |

Native archive and descriptor parity passed; test also cleared decoder input and changed one decoded row to prove independent ownership. No stable allocator-byte or throughput improvement. The predeclared gate required >=15% fewer allocations in **both** native consumers, and the snapshot scan missed it. The stack comparison was neutral on this compiler. Neither edit is a candidate on this evidence.

A separate follow-up can test an owned per-page key arena rather than weakening decoder ownership. Do not infer memory retained or GC latency from allocation counts.
