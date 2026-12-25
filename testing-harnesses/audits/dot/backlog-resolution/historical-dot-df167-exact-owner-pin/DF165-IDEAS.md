# DF165 ideas (beyond the assignment)
1. **Scans that use the cache.** Recall, tier moves and scan windows fetch whole windows even when the disk cache holds them. A window planner could skip held extents
   (`remoteDiskCache` can answer which); verification must keep reading the remote. This is request planning, so DF164's domain.
2. **One policy for memory and disk.** The 64 MiB page cache above is plain LRU. Giving it the same credit would need one shared clock; worth it only if its hits, not GETs, become the cost.

