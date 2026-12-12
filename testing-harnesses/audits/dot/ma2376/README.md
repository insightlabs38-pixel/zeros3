# MA2376: narrow offloaded reads and redundant descriptor opens

Local spans can borrow a bounded existing store descriptor; remote span path opens the stub on each call. Test borrowing only when the held descriptor carries the exact same registered remote-body pointer as the verified sidecar path. On a mismatch, release the descriptor and keep the old fresh-open behavior. Do not change hash checks, invalidation, metadata authorization or publish ordering. Use cold/warm whole and short/rotating signed controls and record actual pack opens/borrows separately from CPU. Retirement/recall/race qualification would remain mandatory for any selected patch. Pending native result.

## Result

12,960 byte-exact signed replies with identical backend GETs and bytes in each aligned comparison. Across 240 requests per arm and short-read lane, stock opened 43–95 pack files; descriptor borrowing reduced that to 4 (39–91 same-generation borrows). Whole controls stayed at 4 opens and no span borrow. Process CPU was mixed: nginx rotated ranges were faster against both stock arms, and zstd varied in sign depending on the control. No blanket throughput claim. MA2380 qualifies the mechanically smaller open count and explicitly checks recall, collection, re-offload and descriptor retirement on integrated DF84/85.
