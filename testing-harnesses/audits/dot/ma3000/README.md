# MA3000 · One shared buffer for warm descriptor and page hashes

The remaining per-descriptor allocation was a 256 KiB buffer
each time a warm memo's descriptor was freshly hashed. Reuse one
buffer per complete catalog scan while preserving the original
limit and separate page-size slice. The comparison is against
MA2999 page reuse, not against fully stock code.

| Warm lane | Alloc old→new | CPU ratio | A/A CPU |
| --- | ---: | ---: | ---: |
| Legacy | 3.17→0.28 MB | 0.524 | 0.932 |
| Paged, shared | 3.26→0.29 MB | 0.267 | 1.557 |
| Paged, edited | 3.33→0.37 MB | 0.634 | 1.088 |

Allocation fell 89–91% in all 18 paired samples. CPU improved
6/6, 6/6 and 4/6, respectively; shared-page timing was noisy
in A/A, so treat the allocation finding as stronger.
All 54 scans and 12 signed replies were exact. Damage still
rejected, archive bytes restored the same rows and the
30 hash-bound/length cases plus missing-file behavior matched.
No global or persistent scratch and no disabled validation.
