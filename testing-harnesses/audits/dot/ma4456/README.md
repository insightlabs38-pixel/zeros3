# MA4456: a narrower explicit repack keeps localized reclaim
Independent localized fixture after prune plus ordinary GC. The 90%-live
cutoff wrote 154,733 B for rank recluster and reached 1,400,832 B ext4
allocation, matching the earlier 50% arm. For fixed-prefix it wrote
977,752 B and ended at 1,384,448 B allocated. The earlier broader pass
wrote 1,351,586 B and ended one block lower (1,380,352 B).
Both lanes kept identical signed current Parquet files and verified deep.
That is a fixture-specific reason to avoid rewriting the almost-all-live
neighboring pack, not a general percent cutoff recommendation.
