# Ideas beyond DF152, ranked by expected effect and evidence

1. **Cheaper reads of relative records (DF153).** A first read through a pack's reference costs 1.2 ms more than the record alone, twice a delta level, whatever the
   object's size (raw/readcost.txt). Most of it is whole 64 KiB pages for a few KiB of copies. If it fell under a delta's 0.6 ms, plans with a read price would also want
   shared prices: on the development set they held 8% less with half the deltas, and only lost on first reads.
2. **Families known at ingest.** Fresh segments mix all families, so each release is compressed twice: in its own pack, then into its family's. Sampled windows taken while bytes
   are hashed could route chunks to a segment per family.
3. **One reference for several packs of a family.** A family above the pack size still repeats its phrases in each of its packs. A named reference would share them, at the price
   of an edge between packs (DF132, idea 2).
