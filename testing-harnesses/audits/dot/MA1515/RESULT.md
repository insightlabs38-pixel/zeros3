# MA1515: qualify an allocation-light raw sampler projection

Use the same 16 byte positions and same seeded generator as DF72. At 512 or more live records, sort the positions in a bounded array, sweep record lengths, and restore the original visit order. For smaller tables retain the incumbent binary search. Deduplicated visits, read limits, logical/physical accounting, cutoff and native compression remain unchanged.

The final test compares the normal engine entry point with the original sampler logic on six real raw packs and seven budgets each. Every sampled-byte tally, estimate bit pattern and budget decision matched. [MA1514](../MA1514/RESULT.md) measured about 50 kB less allocation and one fewer allocation per estimate in the 8,192-record case (6,144 live), with scope limited to the sampler; no new rewrite decision or claim of whole maintenance speedup.

Six focused native tests passed normally and under the race detector, including the store's default raw compression, incompressible control, options/budgets and ordinary raw repack selection. Both Linux architectures built. The whole-source seal was regenerated with unchanged producer checksums; zero-fuzz apply produced the exact tested source.

Patch: [raw-sampler-ordinal-sweep-df7172.patch](raw-sampler-ordinal-sweep-df7172.patch), standalone against pinned DF71/72 engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`.
