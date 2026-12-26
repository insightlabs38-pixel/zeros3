# Beyond DF201

1. **Roots that say they were deleted.** Nothing tells a deleted snapshot or volume from a lost one, so `verify` calls a store sound that has lost one. A line in the journal for each root that is
   published or removed would settle it, and a restore could then put lost ones back unasked. It is a change of what the journal is for.
2. **Commits after the generation.** They are the only metadata without a second copy. An open segment already holds the frames of recent commits as units; if a segment were kept until the next generation
   names what it held, or its unit frames were copied out when it is sealed, no commit would ever be in one place only.
3. **One object out of the domains.** `protect restore` builds a whole store. The piece reader of 16j3 and the set reader give any file and record of a generation without that, so one bucket or
   snapshot could be read from the domains while the store is rebuilt.
4. **Parity over the archive's own blocks.** par2 repairs any 12% of blocks, wherever they lie; 16+2 columns do not. A code over GF(2^16), or interleaved rows, would close that for large files.
