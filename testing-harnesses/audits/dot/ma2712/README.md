# MA2712: Reuse verification sequence slots

The finalized plan already needs one read-number slot per reference. During
logical merge, temporarily put the digest index into that slot; build the
next-use list, then replace each slot with its read number in forward order.
This saves one 4-byte-per-reference backing array without changing schedule,
scratch cleanup, prefetch, reader, or persistent layouts.

The generator preserves the incumbent planner as an independent test oracle.
Controlled test spans 76 grouped fixtures, three budgets, cloned dirty
scratch, and small windows; the ordered member/read arrays, use counts,
retained peak, and scratch contents must match. Also exercises actual
ZeroS3 whole-verification damage and window checks.

| Digest table; references | Stock → candidate allocated | Stock → candidate median |
|---|---:|---:|
| 65,536; one per key | 3.40 → 3.14 MB | 1.71 → 1.80 ms |
| 65,536; shared | 5.50 → 4.71 MB | 13.92 → 12.69 ms |
| 131,072; one per key | 7.15 → 6.63 MB | 4.18 → 3.68 ms |
| 131,072; shared | 11.35 → 9.78 MB | 25.97 → 24.85 ms |

Four in-process repetitions, isolated planner benchmarks. Allocation
improves in every case; timing is mixed on the small controls and these
figures do not estimate full verify throughput. Code-only patch against
MA2709 `181564091a87c519b101d643ddbbba4376b92c61`; refresh the source
stamp when composing the bundle.

Native qualification: six focused and six race groups passed.
Result engine blob: `8b6b8b81ba5a9401aa001363540dec46a9318ecb`.
