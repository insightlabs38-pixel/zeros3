# MA408: compact cached posting spans inside each target rank

**Complete, not selected.** Cache a pair of 32-bit endpoints rather than a slice header for each target fingerprint. Both lengths use the existing directory's 32-bit positions. Reconstruct the slice from the same immutable nodes array when reranking a candidate. Every returned candidate and coverage bit matched the current bounded rank, and native index and complementary retrieval tests passed.

The 4,096-feature lanes consistently used ~65.5 KB fewer allocated bytes per rank. Median latency was 4.13 → 2.29, 1.68 → 1.52, and 3.31 → 3.48 ms; the last is the common/rare mix. The relative timing varies with host load, and MA407 showed that ranking is only a small share of whole-plan runtime. Retain exact candidate code, rather than incur a new closure migration for this alone. The verified MA411 composition is unchanged.

The isolated source pin is b3df85cf0be7ee01f3ec766f40aafaf781929f7ba4b0ed3af1606c5da42e8fbe (MA382 plus bounded shortlist MA404), not the final MA411 source. Copy the included tests and apply candidate.patch on that isolated pin; the benchmark's 'old' is already bounded. No default or cache identity update.
