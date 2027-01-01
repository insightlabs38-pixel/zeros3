# Accepted independent native incremental typed Parquet tree materialization
Exact single 5120 parent 49c31776dd95a403eaa76337a8838be9cd0aed27; final a5ee00543d1cf82fcfae2bb43680f0e2fc040495 SHA256 816f747638314e98683036f968df85ad8b9eeec54124e529d016407b527d2f41. Build, normal panel, producer identity update, race build, focused race, exact patch replay and external verification all exit 0. Actual five source generations, two codecs (NONE/Zstd), six shards per generation: 60 independently read PyArrow files match exact expected source values, counts and metadata. CLI uses explicit local typed parquet-tree, exact optional source commitment, caller-verified prior destination root and atomic publication.

| Phase | Source rows materialized | Source value bytes | Reused shards | Rewritten shards |
|---|---:|---:|---:|---:|
| Full | 21,559 | 7,313,198 | 0 | 6 |
| 20 unselected edits | 0 | 0 | 6 | 0 |
| One dirty shard | 4,096 | 1,356,132 | 5 | 1 |
| Two dirty shards | 5,175 | 1,732,527 | 4 | 2 |
| Schema changed | 21,559 | 7,313,323 | 0 | 6 |

At the unselected stage, actual literal data 43,204/43,020 B, named source 6,793,012/2,262,374 B (NONE/Zstd), unchanged row groups; the full exact native composition proof still reads output. No total physical-read reduction claimed. Actual stale prior, wrong source commitment, incomplete and unsafe reuse controls refuse without advancing the destination. Explicit local interface, ordinary writer retained. One separately qualified feature, not cumulative integration.
