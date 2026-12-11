# LR488: reuse the existing parallel encoder for byte tiles

The experimental writer supplies manifest/body pairs in key order to the existing bounded parallel encoder. Its emitter places independently owned encoded records into the same 4 KiB-fit tiles as the serial arena. Only the current tile and at most one pending manifest are held beyond the encoder windows. Per-record staged and final checks remain unchanged; the experiment aborts on a failed paired read rather than changing the ordinary keep/fallback policy.

Normal four paired repacks for each of plain and rich/history inputs produced identical output pack IDs across serial and parallel tiles, with deep verification and exact sampled bodies. The rich-only race run repeated its four pairs and passed.

| Shape | Serial arena → parallel emitter, median whole repack | Allocated bytes | Faster pairs |
|---|---:|---:|---:|
| Plain | 563→496 ms | 60.26→65.76 MB | 2/4 |
| Rich/history | 798→522 ms | 81.90→87.99 MB | 4/4 |

Parallelism improved the richer case over serial, with more work-window allocation. This does not price the layout against stock parallel repack; LR489 measures that separately. The encoder/tiles remain experimental.
