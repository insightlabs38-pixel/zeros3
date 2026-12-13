# MA2721: Bound deterministic raw-pack sample offsets

Keep exactly the same seeded 16 byte-stratum samples, original
sampling order and byte limits. The first pass records liveness in
a bitmap and records cumulative byte counts only every 128 rows.
Then locate the strata with blocked search. Dead, zero-length and
dictionary rows never receive a sample. The original entry slice is
not rearranged. The second pass consults the first pass's marks.

The reference matched every sample position and total in 250
differential fixtures. Six focused and six race groups passed,
including the incumbent repack screen, archive compression and
quiet-segment admission tests. A separate on-disk normal and race comparison also matched
exact saving fractions, errors and stored read-byte counters for four
physical packs at four byte limits, including zero.

| Isolated selector, four repetitions | Stock → bounded allocation | Stock → bounded median |
|---|---:|---:|
| 96 entries | 720 → 40 B | 2.07 → 2.15 µs |
| 32,768 dense entries | 237.6 → 6.2 KB | 1.18 → 0.94 ms |
| 262,144 dense entries | 1.868 MB → 49.2 KB | 14.25 → 11.41 ms |
| 262,144 sparsely live entries | 376.8 → 49.2 KB | 13.02 → 11.62 ms |
| 262,144 entirely dead entries | 0 B both | 5.27 → 4.02 ms |

These are offset planning measurements, not whole-repack timing
or compression wins. Code-only against MA2709
`181564091a87c519b101d643ddbbba4376b92c61`; experiment result
`618c929c0bbbee84049d65d2a51f2de7f338a00e`.
