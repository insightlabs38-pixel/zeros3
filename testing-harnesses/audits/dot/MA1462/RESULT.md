# MA1462: exact manifest capacity in complete Store.PutObject calls

Four object shapes used fresh stores with a warmed feature fence per bracket. Stock and exact serializers fed the same real Store.PutObject path. 2,080 timed writes were performed, and 120 sampled stored manifests re-encoded identically with the stock writer; their read bodies matched.

| Object shape | Stock → exact allocated bytes per PUT |
|---|---:|
| 1 KiB, shared content | 4,938→4,778 |
| 3 KiB, distinct content | 6,038→5,886 |
| 4 KiB, 20 metadata fields | 8,096→7,510 |
| 192 KiB, multi-chunk | 32,820→32,663 |

The isolated 192-byte saving on the common one-chunk fixture becomes a modest whole-call reduction. Metadata saved more; large data paths swamp allocator effects. Per-pair timing was too mixed to claim a broad PUT speedup. Encoded file and object semantics are unchanged. [Qualified standalone writer](../MA1461/RESULT.md)
