# DF127 ideas (beyond this mission), ranked by expected effect and evidence

1. **The same search for the DEFLATE encoder.** Canonicalizing a gzip or ZIP spends most of its CPU in the same 3-byte chain walk
   that the decoder no longer does. `repIRlongChains` returns identical candidates, but the encoder's work budget is
   counted in walk steps and decides which units are accepted, so stored bytes and older readers' budgets hang on it.
   Prerequisite: a budget that can be computed without the walk, or proof that the budget never decided a stored unit.
2. **Program codec chosen by age.** For text and JavaScript histories more than half the CPU of a first read is LZRC decoding of
   small COPY programs, not the base's bytes. Keeping the programs of recent versions in a faster codec and recoding
   them when they age would trade a few KB per version for most of that time. Needs a price for it in the planner.
3. **Verified bytes that stay verified.** Half of the server CPU of a 1 MiB GET of plain content is SHA-256 of chunks that were
   read and verified moments ago from the same page cache. A cheaper check for re-reads (a keyed 64-bit checksum kept
   in memory since the last full verification) would close most of the gap to servers that verify nothing. It changes
   what a read promises when memory or disk decays between two reads, so it is a contract decision, not a tuning.
