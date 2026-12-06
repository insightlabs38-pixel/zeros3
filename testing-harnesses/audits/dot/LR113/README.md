# LR113: snapshot catalog retention versus page-proof cost

The signed catalog returns summaries, but the current scanner retains
every verified descriptor until it finishes. A visitor that summarizes
each descriptor immediately does not skip any validation. Measure
live heap while the caller retains its result separately from total
allocations and execution time. Fixtures are native 8/40-snapshot stores
with 128/1,024 rows in flat, paged and mixed layouts.

| 40 × 1,024, controlled P4 | Native live / allocated MB | Summary + exact hash/read scratch |
|---|---:|---:|
| Flat | 10.23 / 42.65 | 0.036 / 17.98 |
| Mixed | 11.15 / 51.64 | 0.32 / 34.31 |
| Paged | 11.79 / 59.23 | 0.30 / 48.72 |

P4 disabled automatic GC during the sampled units to isolate allocation;
explicit before/after GC remains. P2 with ordinary GC repeated the flat
win (42.67 → 17.99 MB allocated, 10.22 → 0.027 MB retained). P2
also exposed a paged wall penalty: in the final comparison the
portable-JSON buffer variant took 111 vs 89 ms, despite allocating
60.65 vs 72.41 MB and retaining 0.29 vs 11.78 MB. Keep the plain
flat fast path and do not silently make paged default slower.

Shape evidence: 600 physical page requests represented only 15 unique
page digests on the repeated paged cohort. A hash-only second frame
construction and reused encoding buffer preserve exact portable SHA
but do not remove repeated proof work. All summaries matched, an
unexpected catalog entry still refused the list, and an incorrect
portable identity failed after its intact page tree. The direct digest
and rejected-identity cases also passed under race. No engine change.
