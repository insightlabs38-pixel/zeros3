# MA103: DEX dispatch and checked mask ordering
**EFFECTIVE for the scoped hot paths.** The qualified patch is low-byte opcode dispatch and typed stable mask ordering. The separate merged materialized-source walk did not clear its memory tradeoff. [Method](METHOD.md) · [Reproduce](REPRODUCE.md).
 
| Local scoped measurement | Baseline | Candidate |
|---|---:|---:|
| Loop instruction walk | 4.81 ms | 4.15 ms |
| Fossify Calendar instruction walk | 6.18 ms | 5.61 ms |
| Loop mask setup in producer order | 8.72 ms, 5 allocs | 5.00 ms, 2 allocs |
| Loop mask setup with deliberately reversed input | 302.13 ms | 63.47 ms |
 
The deliberately reversed lane stresses fallback sort and is not typical production traffic. The qualified mask path keeps stable ordering and original geometry checks. Materialized full-encode timings varied; use the narrower results rather than extrapolating per-request latency.
 
**Independent negative:** merging two walks on already materialized input preserves wire and generic fallback behavior, but Calendar went from 58.57 MB allocated to 117.29 MB with growing capacity, or 70.04 MB with a pre-reserve. Its elapsed benefit was not consistent across paired processes. Keep experiment code out of the qualified patch. Use a proven compact/bounded patch builder before revisiting, not a larger guessed reservoir.
 
**Exactness:** 66 complete encode/reconstruction certificates across 11 authentic binaries and six settings; 2,942,138 instruction code units, 726,788 actual callbacks; 896 valid structural layout controls; exact mask image in original and reversed order; 812,993 generic read calls (276,910,141 bytes) verified with identical ordered offsets and sizes. Whole object bytes, recipe and ordered components unchanged.

Qualification: ten focused existing managed lifecycle/compatibility cases passed; two historical wire/encode cases passed under race. Vet and standalone engine build completed successfully. No full system or upstream integration claimed.
