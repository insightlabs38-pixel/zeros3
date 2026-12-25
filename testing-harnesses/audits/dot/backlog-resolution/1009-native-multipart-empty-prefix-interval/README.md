# Dot:291:907 exact empty multipart prefix interval
One early exit in the actual native store path after bucket validation. For byte-lexicographic order, if a nonempty prefix is strictly less than the cursor key and the cursor key does not start with the prefix, every matching key is strictly less than the cursor; no ID or delimiter can change that. The original exact stock function is copied only to the test as a same-store differential oracle. Conditions inside or before the prefix interval remain unchanged. Actual 8192 native active sessions, small control, exhaustive short strings including non-ASCII and arbitrary-byte cases, repeated-key compound ID and grouped/flat pages, ordinary concurrent create/abort. No persisted state, protocol or validation change. Native identity and focused race/replay required before acceptance.

## Result
# 1009 — accepted independent native patch #210, exact empty multipart prefix interval

Exact DF171 owner engine 2a7608a9575728e0673302e294c4d5ef7aaf299a. If a nonempty prefix is strictly below the key marker and the key marker does not start with that prefix, the entire matching byte-lexicographic interval lies earlier than the marker. The original bucket validity check still runs first; only the necessarily empty page returns immediately. Same-key compound ID continuation, empty prefix, grouped/flat and all nonempty paths retain original behavior. No storage, parsing, authorization, network or persistence changes.

Actual native session fixtures 96 and 8192, exhaustive short byte-string proof, exact same-store differential against verbatim prior native listing across prefix, marker, ID, delimiter, limit and missing bucket, ordinary concurrent create/abort. A second 8192-session held-out distribution contains large matching prefix groups. Normal diagnostic arms and signed retained owner pagination tests (prefix range positions, common prefix boundaries, same-key IDs) pass; identity update and rebuilt verification pass; normal and focused race pass. Exact zero-fuzz patch replay matches final engine Git 5b47f60f099525d0dde247ebc74bf2d5d639d264, SHA256 23b66a10a1115f8780c24e8b59cb0bea8aa515aeea5507c8e88b0e4611b7670a. The only other production file edit is the generated producer source identity.

| 128 actual calls (median total) | Stock | Candidate |
|---|---:|---:|
| 96 sessions alpha/ vs beta/ | 164 us | 4.13 us |
| 8192 initial alpha/ vs beta/ | 22.72 ms | 3.63 us |
| 8192 initial alpha/ vs alpha0 | 26.25 ms | 3.85 us |
| 8192 matching-rich holdout alpha/ vs beta/ | 33.77 ms | 4.81 us |
| 8192 matching-rich holdout alpha/ vs alpha0 | 30.00 ms | 5.19 us |

The candidate removes the entire unrelated upload-map walk for this exact zero-page geometry. No whole-S3 throughput claim. A noisy positive equal-prefix holdout first suggested a slowdown. Additional actual same-process 12 randomized A/B and 12 A/A pairs per positive/boundary case gave median ratios 1.031 vs 1.056 (equal prefix), 0.973 vs 0.910 (before prefix), 0.940 vs 0.959 (empty prefix); no reliable regression above observed same-function variation. Acceptance limited to this independent source patch, no cumulative integration. No full qualification suite claim; focused normal, race, original signed tests and producer identity were actually exercised. 210 accepted, 81 remotely published, 129 individually preserved pending the existing publication approval.
