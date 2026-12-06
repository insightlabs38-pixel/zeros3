# LR105: Most of the multi-recipe dictionary win crosses durability groups

The LR104 offline 72-recipe dictionary made a large recovery-independent
byte projection. Here actual J2 logs were parsed with the native group
header, frame CRC and group-digest checks. 192 durable part updates
occupied 192 groups at **1, 8, and 32 writers**. With 32 mixed writers,
96 part records sat among 145 total groups and no group held two part
records. Ordinary PUT-only groups did coalesce (54 groups, widest 31);
the boundary differs by operation, not just by caller count.

For the 32-writer multipart sample the exact dictionary projection
restricted to actual groups was 1,221,888 B, identical to a one-row
window. Offline groups of 32/96 would take 284,158 / 137,002 B. Those
latter bytes would require different durable-group assumptions, so
**do not propose a grouped recipe dictionary from that model alone**.

| Native recipe | Ref count / unique | JSON ref array | Dense binary | Per-record table |
|---|---:|---:|---:|---:|
| Random | 204 / 204 | 19,006 B | 7,141 B | 7,424 B |
| Repeated | 313 / 5 | 29,110 B | 10,957 B | 492 B |
| Periodic | 53 / 2 | 4,980 B | 1,855 B | 125 B |
| Short random | 8 / 8 | 746 B | 281 B | 291 B |

These are exact round-tripped payload models, not persisted J2 formats.
A record-local adaptive table helps repeated refs without crossing a
durability boundary; raw binary is better for unique refs. Deflating the
JSON random recipe yielded 8,061 B, still larger than uncompressed dense.
Deflating repeated dense/table gave 283/207 B, so actual sealed-history
pricing remains separate. No engine patch is selected here.

With legacy hex refs materialized in all arms, model decoder CPU/time
ratios were 0.342× for random dense and 0.166× for repeated table. Those
versions still allocate more than JSON (39.7 vs 23.0 KB and 21.4 vs 15.8
KB per decode) because the model constructs an intermediate typed array.
The native experiment should decode directly into its final ref list
before claiming an allocation win.
