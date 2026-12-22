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
4. **Import straight into packs.** DF125 lets maintenance pack a restored bundle's loose chunks, but the store is 2.5x its
   bundle until then because an import never raises the store format (DF90). An explicit opt-in flag, or a new store
   created at the packed level by the import itself, would avoid the second write; it is a contract decision.
5. **1-16 MiB GET and PUT per-byte cost.** versitygw is ahead there because it neither hashes chunks nor verifies on
   read. A profile of the ingest path (CDC scan, SHA-256 twice, pack write, fsync) is the starting point.
6. **Persistent alias forks (F41)** and **server-side copy cleaning (F36/DF118)** remain valid but need a format change
   and an authorized backend respectively; nothing here changes their evidence.
