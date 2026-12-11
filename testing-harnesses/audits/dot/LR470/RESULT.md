# LR470: physical manifest clustering, no new record format

Test-only treatment: within each unchanged hot maintenance batch, after choosing the compression context, write live manifest records first in their original relative order. Compare with ordinary native repack from the identical sealed input on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Each shape had 3,200 current roots. All six states passed deep verification and all 18,000 returned objects read exact bytes. Pack file bytes and each digest's codec and lengths matched across arms. Pack IDs can differ because physical order changes.

| Model over real offsets, 16 KiB read and 128 B gap | Ordinary | Clustered |
|---|---:|---:|
| Lexical ingest, first 1,000 keys | 1,000 reads / 93,582 B | 6 / 93,582 B |
| Round-robin ingest, first 1,000 keys | 1,000 / 96,255 B | 800 / 96,255 B |
| Rich metadata with overwrites, first 1,000 keys | 1,000 / 100,237 B | 800 / 104,307 B |
| Lexical ingest, 100-key prefix | 100 / 9,445 B | 1 / 9,445 B |
| Round-robin and overwrite, 100-key prefix | 100 | 100 |

Stable partitioning is not lexical clustering: it relies on prior ingest order, and physical-only placement does not help without a reader that coalesces. This receipt models reads; it does not claim measured I/O latency or recommend a default. Next test uses real bounded reads with independent header, decompression and digest checks, charging lookup, sort and memory.
