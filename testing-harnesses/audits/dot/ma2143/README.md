# MA2143: Larger-group compaction scratch

The MA2141 small case was mostly ineligible for reuse because a rollover group can exceed the nominal soft target. Use a reusable scratch sized once from actual victims bounded by twice the group target, clone only winning frame bytes, independently reuse the temporary decoded entries. Oversized group scanning and all CRC/frame checks are unchanged in the prototype.

28 actual ext4 fixture reopens and compactions on a second pinned curl release use 256 KiB groups. Each arm preserves winner offsets, membership sets, live bytes, object bytes after reopen, and the same compaction report (10 groups, 7 copied frames, 3 dropped tombs, 2,612,964 bytes reclaimed).

| Arm | Allocation ratio | CPU ratio | Wall ratio |
| --- | ---: | ---: | ---: |
| Reuse bounded bytes | 0.106× | 0.507× | 0.780× |
| Reuse decoded entries | 0.956× | 0.991× | 0.970× |
| Both | 0.062× | 0.545× | 0.738× |

Medians of 7 pairs. The combined arm wins all 7 allocation, CPU and wall pairs. Combined scratch plus retained copied-frame backing is 271,347 + 8,064 bytes versus 450,560 frame backing for stock, before considering other live allocations. The large allocation delta is total allocation over the whole compaction, not peak RSS. Larger and denser 1 MiB controls remain important before selecting a product patch.
