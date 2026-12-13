# MA2728: Physical repack confirms the batching allocation reduction

Compare MA2726's batching views and in-place filtering with the
pinned MA2709 baseline. Each local run creates 96 partly-dead raw
packs with 98,304 records. Time the actual repack only, excluding
fixture creation and the post-reopen proof. Six interleaved pairs
for each worker count.

| Verify/repack workers | Before → views allocated | Paired elapsed | Paired CPU |
|---|---:|---:|---:|
| 1 | 161.09 → 147.08 MB | 0.987× | 1.000× |
| 4 | 164.20 → 150.18 MB | 1.015× | 1.016× |

Allocated bytes fell in all 12 pairs. Timing split three faster and
three slower at each worker count and stayed inside the decision
gate. This supports a memory improvement, not a whole-repack speedup.

All 24 native runs produced the same five packs, 22,163,103 physical
pack-file bytes, and the same pack identities. After each apply and
reopen, all 32,768 retained chunks matched their original SHA-256
and length. This is a controlled raw-pack workload, not remote I/O
or a compression benchmark. Other selected maintenance changes
will be qualified separately when combined on the exact owner base.
