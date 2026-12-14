# MA2980 · Scale holdout confirms full discovery; scheduled gains are mixed

112,000 actual small ext4 files, six balanced interleaved pairs,
exact A/A and 324 matching captures. Ordered candidates,
directory counts, and the upstream restart/concurrent-publication
oracles matched. Both implementations perform the same fresh
file checks.

| Lane | Prefix full CPU / wall | A/A full CPU / wall | Prefix rotation CPU / wall | A/A rotation CPU / wall |
|---|---:|---:|---:|---:|
| Quiet | 0.753× / 0.739× | 0.928× / 0.918× | 0.739× / 0.743× | 0.787× / 0.809× |
| Reclaim | 0.893× / 0.881× | 1.003× / 0.998× | 0.982× / 0.986× | 1.149× / 1.149× |

Full-discovery candidate timing was lower in 5/6 pairs per lane
and sampled retained heap matched. The quiet rotation A/A also
moved materially and reclaim rotation was near parity, so do
not promise the 20k scheduled gain at 112k. This is native
physical discovery, not a whole-maintenance service benchmark.
