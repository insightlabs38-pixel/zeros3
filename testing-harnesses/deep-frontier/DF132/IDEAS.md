# DF132 ideas (beyond this mission), ranked by expected effect and evidence

1. **Compressed members as reference material.** Wheels, JARs and gems of one project repeat whole DEFLATE members byte for byte: a reference
   makes markupsafe's 69 wheels 29% smaller in the lab (raw/screens.txt). Natively they stay raw, because maintenance judges a raw pack by
   DEFLATE samples of 32 KiB and never sees repeats between members. A repeat test needs the segment hashes of the whole pack; taking
   them at ingest, where every byte is hashed anyway, would cost no extra read (the same place as DF128's idea 1).
2. **A reference shared by packs.** Each pack repeats what its neighbours' references hold. Naming another pack's reference would save that,
   and keep a stable reference as releases arrive, but it makes one pack depend on another: collection, tier moves, offload and repair
   would all need that edge. Worth it only for collections of many packs; none of the measured ones has more than eight.
3. **A grammar over the reference (DF137).** Segments that recur inside the reference itself, and near-copies between its segments, are stored
   again (DEFLATE sees 32 KiB). A second level (reference pages relative to earlier pages) is the smallest hierarchical step to test.
4. **Planning with the pack in view.** The planner now ignores references, on purpose. A joint choice (this family as deltas, that one as members
   of one pack) could beat both: on the CRD set, packs without any delta were smaller than deltas over plain packs. It needs a price for a
   whole group moving, not for one record.
