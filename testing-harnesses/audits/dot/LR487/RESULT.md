# LR487: reuse the byte-tile writer's bounded encoded scratch

Three serial arms on LR485's real writer: allocate each held payload, reuse one 16 KiB arena, or also keep already-owned raw/carried reads without copying. Compressed bytes from the reusable encoder are still copied before its next call; moving the pending pair retains it across a flush. Four paired rounds each on plain and rich/history fixtures. All 24 output states had the same pack IDs within their round, passed deep verification, and returned exact sampled objects.

| Case | Fresh held payload allocations | Arena-only | Arena + owned payload reuse |
|---|---:|---:|---:|
| Plain | 61.55 MB | 59.65 MB | 59.63 MB |
| Rich/history | 83.07 MB | 81.24 MB | 81.07 MB |

Both arena variants allocated less in 4/4 pairs per shape. Elapsed differences varied (combined 4/4 and 3/4 faster in these small samples). Most allocation benefit comes from changing scratch ownership, not from the narrower alias shortcut. This retains the experimental byte layout exactly; next verify whether the existing bounded parallel encoder can produce identical output and improve writer cost.
