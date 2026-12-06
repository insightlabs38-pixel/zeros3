# MA176: verified summaries for signed flat snapshot lists

**Select the flat-only path.** Decode every descriptor using the
existing validator, summarize it immediately, then discard its
entry slice. Reuse one raw read workspace; discard its capacity
if it exceeds 1 MiB. First issue, issue count, ID order, empty
array and single-snapshot show behavior remain unchanged.
Stores with the snapshot-page feature keep the old full scan.

| 40 × 1,024 flat catalog | Baseline | Selected |
|---|---:|---:|
| P2 elapsed | 67.69 ms | 51.34 ms |
| P2 allocated | 42.66 MB | 17.98 MB |
| P2 result-held live heap | 10.22 MB | 0.027 MB |
| P4, automatic GC off, elapsed | 57.55 ms | 46.29 ms |
| P4 allocated | 42.65 MB | 17.98 MB |

Six rotated repetitions. Result-held live heap keeps the full
baseline scan result available to its caller; this is not RSS
or permanently retained memory after an HTTP response.
The paged control still uses the old scanner, with matching
P4 aggregate allocations and identical native replies.
The maintenance/GC scanner still requests complete verified
descriptors and is not routed through the summary visitor.

Six concurrent signed readers matched exact summaries on both
flat and mixed stores. Unexpected entries still refused the entire
list in original first-error order, while a healthy specific
snapshot remained viewable. Twenty-three ordinary and eight race
top-level tests, standalone build/vet and exact patch reapply passed.
