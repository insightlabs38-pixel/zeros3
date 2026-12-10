# MA850: isolated 4 KiB output sizing resolves most of the Git oracle's allocation penalty
**17,280 exact requests**, 90 measured lanes. Compared incumbent whole reads, compact proof-only spans through the native 256 KiB batching helper, and the same spans through a private exact-sized short writer. Sized and unsized lanes had identical source counts, cache results, retained plan bytes and output. Valid 4 KiB results, successful output, failed-after-write privacy, short output and oversized-write rejection passed.

- Sizing eliminated **~49.5–50.1 MB per 192 requests** in each lane, equivalent to approximately one avoided 256 KiB allocation per response. At 2 MiB, sized allocation was **.173–.191×** of the earlier proof stream. Uniform and 82%-hot consumed **.070×/.350× CPU** and **.062×/.311× allocated bytes** vs the incumbent.
- With every read on one already cacheable hot pack, the sized oracle still used **2.679× CPU / 1.920× allocated bytes** of whole-cache reads. Sizing does not remove the hot-object counterexample.
- This test-only helper is deliberately narrow. Independently revisit the earlier [LR20 capacity hint](../LR20/README.md) against DF63 rather than installing this exact-length helper across unrelated producers. Neither replaces the incumbent nor weakens proof checks.
[Paired results](raw/summary.txt), [all native receipts](raw/oracle.log).
