# LR631 — source-archive recall holdout

Four unmodified upstream releases each from curl, nginx and
zstd; pinned SHA-256 in source-sha256.txt. Contiguous pieces of
those files are stored as ordinary objects, cold-packed and
offloaded with the grouping control enabled (4 MiB pack threshold,
arrival-only grouping instead of default ownership cohorts).
This tests real content geometry, not default bundle prevalence.

| Release family | Pack bodies | Signed GETs, stock → grouped | Extra wire bytes |
| --- | ---: | ---: | ---: |
| curl | 8 in two bundles | 8 → 3 | 6,616 (0.061%) |
| nginx | 2 in one bundle | 2 → 1 | 1,328 (0.052%) |
| zstd | 4 in one bundle | 4 → 2 | 3,464 (0.064%) |

Every packed output matched stock byte-for-byte and every
acknowledged source piece read back exactly. Counts matched both
with and without a 15 ms loopback range delay. Elapsed times were
mixed: the candidate lost on the single delayed curl pair even
though it used fewer GETs, and won on the delayed nginx/zstd pairs.
Timing is not a basis for a general speedup claim.

Use the pinned DF79 package, add LR629/lr629_test.go and this
directory's lr631_test.go. Export LR631_CORPUS pointing at a
directory containing the twelve verified tarballs, then run
go test -short -v -run '^TestLR631SourceArchiveRecall$' -count=1 .
The largest source-derived bundle held six members, far below
the wide-trailer regime where MA1990 starts to pay off.
