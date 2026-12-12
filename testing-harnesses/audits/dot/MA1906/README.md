# MA1906: Qualify bounded writing for large similarity tombstone files

Pinned DF79, separate from the MA1905 streamed reader. Above 16 KiB,
write and hash the same ordered uint32 IDs through a bounded 16 KiB
buffer. Small files still use the original helper. A fresh temp file,
file sync, close and rename order are retained. The generation
publisher still owns directory sync and its current-pointer fence.

[MA1902](../MA1902/) found 2.10 MB→18.65 kB total allocation per durable
524,288-ID write (median wall 4.31 ms both). The clean variant passed
five focused and four race checks including native publication recovery,
file byte/ID equivalence, refresh and compaction, and both Linux builds.
No serialization, deletion behavior or durability claim beyond these
tests changed.
