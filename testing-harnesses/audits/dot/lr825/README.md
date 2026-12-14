# LR825 · Exact roster fences before adding a negative filter

[Channel-Billed Cuckoo, ATC '26](https://doi.org/10.1145/3828523.3857012)
makes index cache footprint a first-class cost.
[DART, SIGMOD '26](https://cs.purdue.edu/homes/csjgwang/pubs/SIGMOD26_DART.pdf)
separates a shallow directory from the indexed keys. This audit only
transfers that separation; neither full-key removal nor concurrent
mutable index design applies to ZeroS3's transient sorted roster.

Compare an 8-bit fence, an added 8 KiB negative bitmap (same prefix
or an independent digest word), and 12-/16-bit direct fences.
Retain and compare the full digest for every possible match.
Generate four hit-rate sets through uniform and adversarially skewed
digest geometry; verify every result against exact set membership.
Charge the resident 1,028 / 16,388 / 262,148 bytes of packed ordinal
fences (a Go int prototype may use twice these sizes). Counts are
comparisons, not CPU, cache misses or allocations from a Go process.

On 8,192 uniform digests at 75% hits, the 8-bit fence made 71,532
comparisons. Either bitmap reduced this to about 53.7K, but added
16,000 bitmap checks. The 12-bit fence reduced it to 25,898 without
a bitmap; 16 bits reduced it to 13,170 at 256 KiB fixed cost.
At 262,144 digests the independent filter rejected just 78 of
roughly 4,000 misses in that same mix. A shared prefix also made
the prefix bitmap useless; the exact fallback still matched.

Do not add a default bitmap. The 12-bit fence is the next bounded
native comparison only if a large and naturally mixed roster shows
the 8-bit search itself, not body loading, on CPU profiles. Keep
the qualified 8-bit candidate independent of this result.
Reproduce with `node lr825/fence-model.js`.
