# DF125 ideas (beyond this batch), ranked by expected effect and evidence

1. **One content index for the optimizer across slices.** After DF125 an online slice still spends about 15% of its CPU
   building COPY indexes and 14-17% decoding packed content it has read before (dev profile). A bounded, disposable
   index per recent base, kept with the plan cache, would attack both. Prerequisite: measure how often the same base
   is indexed again (class.py, `DF125_PROF` style profile), and price the index bytes against the CPU they save.
2. **Whole reads of deep deltas.** The remaining p99 gap to plain files is decode CPU (DEFLATE, LZRC, SHA-256), not
   disk: overlapping only hides part of it. Candidates: a seekable digest (verified per piece, so SHA-256 of the
   whole need not gate the last bytes), or parallel frame decode of one long COPY. Needs a proof that the visible
   integrity contract is unchanged.
3. **Plan the retirement of versions, not only their arrival.** When old versions go, survivors return from delta to
   CDC in one burst. A plan that prices expected lifetime (keep-last-N is visible in the journal) could keep a base
   that will survive. F40 rejected lifetime ordering of packs; this is about base choice, which it did not test.
4. **Loose large chunks from any other writer.** `maintPackLoose` still counts block slack only. DF125 removed the two
   writers known to leave large compressible loose chunks; a sampled compression gain in that rule would cover
   unknown ones (F45's alternative 2) at the cost of sampling incompressible chunks once.
5. **1-16 MiB GET and PUT per-byte cost.** versitygw is ahead there because it neither hashes chunks nor verifies on
   read. A profile of the ingest path (CDC scan, SHA-256 twice, pack write, fsync) is the starting point.
6. **Persistent alias forks (F41)** and **server-side copy cleaning (F36/DF118)** remain valid but need a format change
   and an authorized backend respectively; nothing here changes their evidence.
