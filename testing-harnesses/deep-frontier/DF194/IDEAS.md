# Ideas beyond DF194
1. **Serving plans with shared prices.** DF152 measured -8% bytes, -12% writes and half the deltas when the planner prices what a pack shares once, and rejected it because first reads rose by a third: a relative
   record cost twice a delta level. With units and anchors that premise should be measured again; `shareLinks` holds the two weights.
2. **Ranges of relative records.** A 4 KiB read of a 64 KiB chunk still rebuilds and hashes the chunk, so it needs the units of all its copies. Digests of 16 KiB blocks in the record would let it take a quarter, for about
   100 bytes a record. It pays only where large chunks are relative and read in small pieces.
