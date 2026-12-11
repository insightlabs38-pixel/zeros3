# MA1392: fused URL sizing and dense-only table encoding

On the qualified MA1386 baseline, compare stock, the MA1382 two-part size gate, and a single-pass length tally with the byte-table encoder restricted to pages classified as densely escaped. Signed path only for this experiment; no canonical auth code changes. All 4,200 timed response digests and lengths matched.

- Dense escaped lane: fused variant kept allocation at 1.29 MB instead of 3.20 MB. P95 medians 3.55→3.30 ms at one client and 14.48→10.55 ms at four, 7/7 wins in both.
- Escaped-tail lane: 782→508 KB at one client, 780→508 KB at four. Four-client median p95 6.24→4.78 ms (6/7); one-client p95 mixed and slightly higher (3/7).
- Long ASCII allocation and four-client p95 were effectively flat, but short ASCII four-client median batch wall per response rose 0.359→0.454 ms (0/7 wins), and skewed safe four-client p95 rose 3.28→3.93 ms. No default selected. A/A and GC-counter replays should test the control variability before choosing how much logic to keep.
