# MA3: persisted locator lookup and run-open memory

**Verdict: EFFECTIVE on the native persisted-locator paths.** No format change.
Pinned Q1 tested engine `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`, lines 4179–6130 from `mergeLocIndex` through
`newLocRunSet`. Reviewed the resident filter/merge path, snapshot publication, run format/cache, exact lookup and streaming cursors.

| Change and scope | Incumbent | Candidate | Result |
|---|---:|---:|---|
| Reuse fingerprint span, warm run miss, 1,048,576 rows | 60.19 ns | 34.39 ns | −44.8% paired median |
| Reuse span, warm run hit, 1,048,576 rows | 92.16 ns | 81.66 ns | −17.6% paired median |
| Short buckets plus reuse, 25%-hit mix, 1,048,576 rows | 71.68 ns | 47.03 ns | −34.2% paired median; noisy positive-only lane |
| Slab decode, 1,048,576-row run open | 7,349,212 B/op | 3,416,952 B/op | −3.75 MiB allocated per open (−53.5%) |
| Slab decode, 1,048,576-row run open | 5.50 ms | 4.78 ms | −13.0% paired median; worst pair near parity |

Seven matched repetitions. Near-pure miss cost improved across all three run sizes with span-only.
Short-bucket search helped several mixed lanes, but was slower than span-only on small/medium misses and hit noise was material.
Use span-only first; keep short as an alternative with distinct workload tradeoffs. Do not stack them.
The open variant validates the same CRC before using bucket bounds. It also checks bounds before slicing.
No resident locator, disk layout, reclaim, or whole-store/S3 latency claim. Open figures are heap allocations, not RSS.

See [raw measurements](raw/ab-summary.tsv), [test receipts](raw/qualification.txt), [reproduction](REPRODUCE.md),
and [source-only follow-ups](REVIEW.md). The independent slab-open and span-only diffs merit live-tip qualification and map regeneration.
Default sealed engines may use multiple index representations; test the actual hit/miss, warm/cold and retired-pack mix
before quoting a deployment benefit. MA4 should start with the cursor-initialization error edge, then continue the next range.
