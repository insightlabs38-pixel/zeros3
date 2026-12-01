# DF19 frozen confirmation protocol

Written before any held-out load run. The candidate engine is the commit
that adds this file: `inflateExact` for pack records, restartable blocks
and XD frames; the bulk-read yield is present but off by default
(`readYieldBytes = 0`). The baseline is `abb44c5` (DF18 head) built with the
same harness file.

Held-out corpus: `fixtures.tsv` (TypeScript, caniuse JSON, sed tar, sed
tar.xz, libcurl .so, mime-db JSON, and every member of three sed and three
gzip release tars; 4,462 keys, 126 MB; corpus digest `e04ea7d9…`), acquired
twice in opposite order with identical digests. No family was used during
development. Stores: `cdc-z` and `delta` built by `TestDF19Build` with the
candidate.

Points: `matrix.py … confirm` (15 points: r4k 4/64, r64k 16, whole 1/16,
small 16, seq 4, mixed 2/8/32, mixed zipf:1.1 8, mixed hot 8, mixed with
PUT/DELETE writer 8, mixed cold 8), GOMAXPROCS 2 on CPUs 0–1, 10 s
measured after 3 s warm-up (cold: none). Two repetitions; the second lists
the arms in the opposite order. A point's ratio is candidate/base of the
mean of its two repetitions.

Rules, per store:

1. Every request in every run returns exact bytes (0 failures) and every
   acknowledged PUT reads back exactly.
2. Median throughput ratio across the 15 points ≥ 1.10.
3. No point's throughput ratio < 0.90.
4. Median CPU-per-request ratio ≤ 0.90.
5. Median all-request p99 ratio ≤ 1.00, and no point's all-request p99
   ratio > 1.25.

A rule failure is reported as such; nothing is re-run to change a verdict.

Erratum (after the runs): the confirm plan has 14 points, not 15; the point list above is the one that ran.
