# DF137 ideas (beyond this mission), ranked by expected effect and evidence

1. **Plan deltas with the pack in view.** Two-level packs without any delta come to about the size of deltas plus packs (raw/screens.txt, last part:
   crossplane 88 KB against a store of 148; Vue 720 against 647; pdf.js 2952 against 2324), and the new packs under deltas are smaller than the store was. The planner prices a chunk alone, so it neither
   sees that a small member costs almost nothing next to its family nor that a delta takes phrases out of a pack. It needs the price of a group moving.
2. **Reference material inside compressed members.** Packs of wheels or JARs hold equal DEFLATE members, but raw packs that sampled DEFLATE cannot shrink
   are never looked at for repeats between records. The pack sketches (maintMergeRepeats) read a pack once anyway; keeping them for raw packs too would show such packs.
3. **Sketches made while bytes are written.** Every sealed pack is read once per process for its sketch. The segment hashes could be taken at ingest and kept in the
   plan cache; a restart of a large store would then read nothing.
