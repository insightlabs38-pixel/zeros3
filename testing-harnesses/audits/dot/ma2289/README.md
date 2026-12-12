# MA2289: stop retaining original input once the staged payload owns it
Pinned DF82/83 `0796cc9e` / engine `649a7525`, on ext4 and Go 1.27. The stock prepared-window entry keeps both a decoded read slice and the independently cloned compressed payload. The candidate drops only the redundant read-slice field; uncompressed payload still aliases the original until written, and transported payload, ordering, checkpoints, budget and error handling are unchanged.

Six A/B/A rounds for each fixture and lane, 108 exact pack digests plus exact entry lists. The callback read real 32 KiB windows of release TARs from files into owned buffers and verified input digests. At the first real writer checkpoint, force GC and measure HeapAlloc delta from pre-stage: this isolates one ready window, not RSS or production peak. The raw control necessarily retains the input. Separately measure normal compressed staging with no forced GC checkpoint.

| Release | Compressed live heap MiB stock/candidate/stock | Raw live MiB | Normal CPU candidate/stock1 and stock2 |
|---|---:|---:|---:|
| nginx 1.28.3 | 4.075 / 2.449 / 4.077 | 2.266 / 2.265 / 2.266 | .996 / .995 |
| curl 8.17.0 | 4.401 / 2.780 / 3.781 | 2.266 / 2.265 / 2.266 | .952 / .924 |

Normal-stage allocated bytes were within about 2.5%. This is chiefly a retained-memory change (1.0–1.6 MiB less against each stock median in the controlled window), not a general CPU promise. No threshold, file format, encode/decode or verification change. Run `bash ma2289/run.sh` from the audit harness root.
