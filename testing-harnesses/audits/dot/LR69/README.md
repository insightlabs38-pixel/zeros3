# LR69: lifetime-aware CLR decoder indexes

**EFFECTIVE for retained decoder index memory, not a throughput claim.** A practical last-phase plan tracked physical aliases separately from logical row keys and released them after their last possible table stage. Wire format and data identities are unchanged. [Method](METHOD.md) · [Papers](PAPERS.md) · [Invariants](INVARIANT.md) · [Reproduce](REPRODUCE.md).

| Actual instrumented native decode | Stock | Phase release | Class builds |
|---|---:|---:|---:|
| Roslyn 4.14.0 peak directory arrays | 23,087,493 B | 14,590,486 B | 27 → 27 |
| Roslyn sampled live heap delta | 35,070,680 B | 31,414,264 B | same |
| Json.NET 13.0.4 peak directory arrays | 4,142,847 B | 2,488,979 B | 22 → 22 |
| Json.NET sampled live heap delta | 7,097,496 B | 6,519,712 B | same |

- **Real corpus.** Eleven official releases produced 1,545,066 ordered decoder calls across 277 distinct directories and fully restored original bytes. Both practical phase variants took peak row/heap directory arrays to 58.3–63.2% of stock, without a rebuild on any release. A much simpler boundary-only lane used 82.9–89.6% and barely moved the sampled heap.
- **Oracle distinction.** Perfect future last-call knowledge took directory peaks to 36.1–45.3% with no rebuild, but requires knowledge not available to the ordinary stream cursor. Blindly clearing at each phase reached phase-oracle peak bytes while rebuilding 25–29 directories per release. The variable-size bounded simulations separately price weighted rebuild costs; heuristic future-distance is not an exact optimum.
- **Physical caveat.** The heap rows above measure phase snapshots after forced ordinary Go GC in a separate diagnostic run, relative to that process immediately before decode, not high-water RSS or GC-independent peak. Allocation totals were almost unchanged: ~2 KiB for the phase plan on the two sampled sources. Index sizes count unique shared arrays only once.
- **Timing.** Native decode timings were mixed across the two releases and three repetitions. The cheaper sampled schema plan eliminates a full row-descriptor scan, but still has a whole-decode tradeoff on some runs; no blanket latency win. Independent source and raw results are preserved, with no production-format change.
- **Exactness.** Full-scan phase, schema sampling, and fixed boundary controls match the scoped native releases; the full phase implementation also matched 174 ordinary plus 54 additional held-out native cases. The phase integration also passed nine scoped root tests, standalone build, vet and 30 race-enabled native cells. No signed-service or disk storage claim.

- **Disposition.** Preserve the phase and schema-sampled patches separately; do not change the cumulative preferred engine for this batch. At a 64 MiB Go soft limit the sampled plan was 0.958× stock Roslyn and 1.040× Json.NET in four repeats each. This supports a memory-sensitive case, not a broad CPU rule. The coarse boundary patch is also preserved as the lower-complexity control.
