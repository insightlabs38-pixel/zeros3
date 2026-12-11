# MA1583: right-size journal prefix hashing when most work is already verified

Pinned DF73/74 integrated source `6a060cad098a2347326645d02fff33bf072a0d93`.
The incumbent allocates a 1 MiB buffer even with no unverified
hash blocks, and allocates the same buffer and worker setup for
a small final block. The shadow returns after copying all reusable
hashes and handles one dirty block inline with scratch no bigger
than the unread extent. The worker fan-out is unchanged for
multiple blocks; queue capacity tracks only the outstanding count.
Hash values, reused verification and read counts are unchanged.

| Input | Allocated bytes per eight isolated calls: stock -> candidate |
|---|---:|
| All full blocks reusable | 8,393,152 -> 1,024 |
| 683-byte tail after reusable blocks | 8,394,832 -> 8,320 |
| Fresh 8 KiB prefix | 8,393,936 -> 67,456 |
| Multi-worker full-block control | ~16.8 MB -> ~16.8 MB |

Valid real namespace histories, five public-entry cursor reads per
arm/pair, exact previous and current proofs across all 90 calls:
fresh allocated 79% less; checkpointed 15% less; sealed + append
30–31% less. The sealed lane used 25–54% less CPU in its three
pairs. Checkpoint timing mixed, so this is an allocation selection,
not a blanket speed claim. Production-only requalification follows.
