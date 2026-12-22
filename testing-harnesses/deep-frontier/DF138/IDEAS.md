# DF138 ideas (beyond this mission), ranked by expected effect and evidence

1. **Plans that know pack references.** On one fresh pack the confirmation set is level: similar full roots cost little when DF132's reference spans them, and
   much when they lie in different packs. Either maintenance puts the roots of one family into one pack (B5's layout knows families), or the planner prices
   a root at what its neighbours leave of it. Evidence: OUI 4476 KB as packed by time against 2191 in one pack, with no change of plan.
2. **Proofs that share work.** Regrouping a history is worth its bytes but not its proofs: each member is read whole (about 6 ms of CPU per MB). Members of one
   block share the base and most of their bytes; one pass over the base could feed all their digests. It would let blocks be rewritten often.
3. **Joint blocks for windowed contents.** Histories above 32 MiB with small edits (database dumps) keep plain deltas. The block format allows
   256 MiB; matching, proofs and planning would have to run in windows.
