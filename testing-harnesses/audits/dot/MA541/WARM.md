# MA541: longer reopened namespace runs confirm the curl mixed case

Exact tested source 0b92e2651bba501ebe96fdd5de07935b0b03ed7a64c6c63e970d5ccfe1d4d5e0 applies MA534 atop canonical MA524. The larger denominator needed a harness-only type conversion; receipts include the failed first compile. Engine change remains the tested namespace patch.

**14,155,776 exact timed lookupObject operations** with already-resident V4 pages. All six fixture builds had identical key digests, table shape and signed correctness results, including 432 signed HEAD and 18 signed LIST requests. No CPU claim for the HTTP requests.

| Cohort | Warm hit, old → candidate CPU ns/op | Warm mixed, old → candidate | Candidate/identical-base alias, mixed |
| --- | ---: | ---: | ---: |
| curl 8.21 | 1,021.5 → 754.5 | 1,000 → 680 | 0.678× / 0.710× |
| nginx holdout | 906.5 → 662.5 | 906.5 → 579 | 0.700× / 0.710× |
| Lua 5.4.9 | 695.5 → 498.5 | 710 → 541 | 0.841× / 0.929× |

Across all three, both miss pairs favor the candidate. Keep Lua hit's split against aliases (0.767×/1.075×) rather than treating its direct median as universal. The previous curl mixed outlier did not repeat at the longer invocation size. Current support is warmed native namespace operations in this environment. Selection still requires targeted race/vet/build on the same hash; signed Parquet is running separately as a correctness control.
