# Exact optimizer shortlist selection: held

The optimizer shortlists bases by score, then by base ID. This screen isolated exact-capacity output and a bounded worst-first heap that only runs above a score-map threshold. It did not change eligibility, scoring, age, region coverage, candidate count, or key ordering. Both variants produced identical complete candidate and coverage digests to stock on all synthetic cases and both classes of real inputs.

- The 4,096-holder complete synthetic panel improved with the bounded heap: 863 → 604 KB per rank and median 3.07 → 2.40 ms (4/6 strict neighboring-stock wins). At 193 holders it saved 8.3 KB, with 4/6 wins. Sparse and filtered controls saved little.
- On 411 actual ZeroS3 source files, only one target crossed the rare-score heap guard (max 234, median 20). In the heavy class the heap saved ~638 B but measured 373 → 382 µs and beat both flank controls in just 2/6 rounds. Light inputs saved no memory and were slower on the heap variant. Exact output capacity alone saved ~20 B in the heavy class and produced no reliable material effect.
- Keep both production paths unchanged. Leave exact selection as a reproducible lead for traces with repeated, genuinely large fanout. The older-generation shortlist hypothesis from the literature remains separate: it changes candidate choice and needs post-prune bytes and signed cold reads, not merely a faster rank.

Proof digests: synthetic 7dc4b19e90b96fdab398ae046a4108ae3874d86647df5cd861114198bc40969d; real de17be10ba3f9aa4281396b7fe1e1b54562d4dce4919274d99bf478e997e21ce. The [scripts and raw benchmarks](region-shortlist-reproduction/README.md) are retained without modifying the native engine or cumulative patch.
