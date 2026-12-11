# MA1152: clean current-source serving portfolio

**Qualified rebase of the MA1147 portfolio** onto closed read-only DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3` (engine SHA-256 `e23656a27154fa6fe44ba87f953754e567f9440e00e7cc94a202492ba33ee2e6`). Includes scoped manifest-root pricing, generation-safe FIFO, post-open sparse offset promotion, and sized root data reads. One standalone patch against the named baseline, not a stack.

- Normal and race each checked 224 exact signed packed ranges and nine whole responses over the combined scope, with deep Verify and no fallback.
- Current DF69 live-vs-replay namespace and DF70 cached-piece prefetch accounting controls passed in both builds. The 128-ref root charge stayed 8,804 B; correct live-incarnation eviction at **37,008 B** under the diagnostic cap. Small/wide offset tables **392/32/160 B** at 48/128/640 references.
- Byte-exact zero-fuzz reapplication. Full producer key block stayed unchanged, strict producer check passed; only source stamp regenerated. No on-wire/storage format change.
- This is a current-source functional qualification. MA1143 and MA1141 measure their respective components on historical source; there is no new combined throughput, device I/O, or RSS claim. No production merge.
