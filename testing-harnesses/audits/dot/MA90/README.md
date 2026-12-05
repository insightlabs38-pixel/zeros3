# MA90: Exact Parquet encoder assembly and cuts

**EFFECTIVE.** DF40 71441eebdf2d614abc7c912fd19a150460d65c1b lines 126836–127316, with a stream-cutter cross-anchor. LR53 had already qualified the delta reader. [Retained patch after LR53](patches/qualified-after-lr53.patch) keeps all per-occurrence emission, original wire and storage identity unchanged.

| Measured case | Before → after |
|---|---:|
| Indexed 1,024-column table, 8,192 chunks | 541.16 → 525.69 MB cumulative allocation, 9,752 fewer allocations |
| Same wide table, eight additional time pairs | Paired median 1.012×, no established speed change |
| Original DuckDB plain fixture, eight additional pairs | 2.24 → 2.03 MB, 0.842× paired time |
| Wide footer snapshot alternative | 1,029,044 fewer source bytes and one fewer call, not retained |

- **Assembly:** combine emission-accounting and recipe membership in one identity table without eliding callbacks or changing first class attribution. The wide fixture delivered 4,482 occurrences and 68 unique emitted identities. Exact callbacks include all duplicates and match original failure ordering.
- **Allocation and copy paths:** reserve bounded actual segment counts, copy contiguous records up to the existing cut decisions, and transfer verified value slices directly rather than causing the analysis structure to escape through a callback. The isolated segment sizing saved 6.35 MB in the wide case; total qualified path saved 15.47 MB. The initial pointer-callback prototype incurred ~16,000 excess allocations on that file and was not selected.
- **Chunk cut:** replace the division check for a 32-bit hash fraction with a precomputed reciprocal and the exact residual check; do not retest a cut already triggered inside the same record. This changes no gear hash, boundary, limit or digest. Checked 16 divisors at 8,192 seeded values each and around their exact multiples, plus trace/state comparison on records. The large compressed lane remained dominated by other work.
- **Footer snapshot not retained:** same output on healthy fixtures, but fails to report an error injected for the original late read. This is a useful I/O price, not a valid default under the generic reader contract.
- **Qualification:** 14 producer/mode cases and 56 exact slice receipts. All four cut modes, forced explicit layout, mixed opaque data, exact component order/accounting and benign sink failure at occurrence 17. Three reopened native objects produced 12 matching signed reads; race, build/vet and clean patch application passed. Both warm CPU bounds and cumulative allocation numbers are separate from persisted bytes.

[Reproduction](code/run.sh) · [observations](raw/timed.txt.gz) · [summary](raw/summary.tsv) · [exact evidence](raw/exact.txt.gz). MA91 continues at DF40 line 127317.
