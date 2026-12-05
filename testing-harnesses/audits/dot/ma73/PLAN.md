# MA73: framed delta cost and windowed encoding/reading
DF39 a87a40f2, contiguous 103,053–105,113, ending before the model container.
LR35, LR38 and LR41 already cover major exact index/RSS mechanisms; don't
repeat them. Inventory in-range declarations and inspect relevant callers.
1. Independently validate the exact envelope oracle, estimator bounds and
   default literal samples. Separate frame overhead, discarded program
   staging, varint math, and the heuristic stop rule. Preserve winner ordering
   where seeking a CPU change; reject any misleading "hard" bound.
2. Distinguish in-memory matching from windowed complete file work. Measure
   framed payload/metadata allocation, late range reads, reusable writer/reader
   scratch and output/window alignment. Use checked ZW1/2/3 generation and
   exact target/frame hashes over dense, sparse and authentic changes.
3. Investigate independent W-encode/recode/metadata opportunities, including
   indexed base I/O and capped allocation. Preserve caller admission, exact
   source and per-frame verification; avoid duplicate work on LR35/LR38 tags.
   Qualify focused ordinary upstream tests and exact round trips, retain
   negative results and explicit follow-up.
