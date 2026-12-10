# MA1031: exact delta estimator and literal-only scoring

Decision: retain the tested patch for pairing with native graph qualification; isolated result, not an end-to-end gain. Integrated DF65/66 097a411.

- Three independent changes: use only positive literal lengths when refinement reads no other estimate fields; fuse structural counting and first-use numbering with an eight-entry local path and exact map fallback; let the synchronous estimator borrow one full literal span instead of copying it. No change to sampled bytes, ranking formula, emitted program, or codec format.
- Exact structural stats and all estimate fields compared with original over 348 programs, four estimator configurations and exact first-use ordinal tests through 139 bases. Inputs included long literal split boundaries, fragmented or single literals and matcher-produced programs on three real compressed archives with deterministic edits. Literal SHA receipts checked unchanged input. Windowed delta, native sparse graph, shared windowed audits passed three times. B7 and DF30 environment-specific cases skipped.
- At 1,024 copies: one-base stats 11.1→6.0 µs; four-base stats 15.2→7.5 µs; 139-base stats 32.8→20.1 µs and 13.4→9.1 KiB allocated. Fragmented full estimate effectively flat.
- Single 32 KiB literal benchmark: median ~36 KB→8 B allocated (sample copy plus secondary pool effect); old timing varied widely, so don't extrapolate the median speedup to the planner.
- Literal-only route avoids sampling and compression entirely; real graph can do better by reusing LitBytes from the already computed ranking estimate, to be confirmed independently with exact plan receipts (MA1033).
