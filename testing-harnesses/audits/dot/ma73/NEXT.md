# Next

1. LR45: survey very recent work on range-serving versioned data at the
   compressed/deduplicated storage boundary. Look for repeatable native tests
   on target windows whose upstream source chunks straddle execution and proof
   boundaries. Separate persistent bytes, I/O amplification, authentication,
   and cache-retention cost; check prior LR and Duet before choosing a distinct
   prototype. The 34 MiB stock MA73 file amplified encode ReaderAt bytes 4.49x;
   examine exact upper-bound match pruning and multiple page-sequence merges
   against repetitions, relocations and never-before-seen edits. No format
   revision without a measured advantage.
2. MA74: from pinned DF39 line 105114, begin section 16g (ZN7 model container and
   following helpers). Reconcile latest upstream completion and Duet ownership
   before locking the exact line range. Focus structural memory and lookup cost,
   not repeating prior scan-level or generic dictionary experiments.
3. Open MA73 follow-ups: use aggregate seek/table diagnostics to justify
   separately preallocating/streaming trailer metadata; quantify ordered
   parallel index insertion effects before changing the 2+ worker kernel.
   Test recode writer metadata with non-trivial seek-charged inputs, and avoid
   bypassing per-frame SHA to claim sparse performance. Choice quality needs
   separately priced ranking experiments; a correct upper bound alone cannot
   improve the unchanged heuristic. Partial-writer semantics are an open,
   previously examined concept (MA72), not a selected MA73 change.
