# DF76 ideas

- **Repeat screen against the dictionary.** `lzrcRepeats` looks only inside the block. With a pack dictionary,
  the dev `.gz` mix saves −12.5% instead of −9.2%. Seeding the probe's 4K-entry table from a sample of the
  dictionary (it is fixed per pack, so this can be done once) would catch blocks whose repeats lie in the prefix.
  Measure false-positive parse cost on random packs that carry a dictionary.
- **Probability adaptation in any future LZRC generation.** Replaying the coded bits with a fast-start shift
  schedule (2,2,3,3,4…,5 then 6) saves ≈0.8% (up to 2% on JSON) for 64 KiB blocks that start from a reset model
  (`code/zeros3_df76sim_test.go.txt`). That is too small for a generation on its own. If a format change is made
  for another reason, include it: it needs a per-probability count (pack into the uint16 alongside 12-bit
  precision) and a few ops per decoded bit.
- **A deep encoder budget for archival-only passes.** Two-step parse at depth 24 gives −0.86% for ≈1.25× encode
  CPU, and depth 32/nice 64 gives −1.04% for ≈1.3×. If maintenance ever separates "write once, rarely read" cold
  data with spare CPU, the encoder knobs are the cheapest lever. Do not add this as a mode without such a caller.
