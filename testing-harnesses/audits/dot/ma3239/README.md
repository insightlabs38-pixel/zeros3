# MA3239: Detached bounded multipart roster churn

The identity-only base, frozen timestamps and 32-entry delta hold
no upload or part-map pointers; one builder is allowed and a stale
capture is not installed. The base reserves logical headroom for
copied delta fields. Overflows use the existing full live route.

1,536 flat pages matched the live Store oracle across normal/race,
including compound same-key markers and a forced post-capture
insertion that rejected stale publication. Workloads use real
release-tree paths and typed simulated membership edits.

48-page churn method medians:
| Family | Live | Pointer view (held) | Detached |
| --- | ---: | ---: | ---: |
| curl | 64.8 ms / 7.82 MB | 3.98 ms / 0.48 MB | 7.95 ms / 4.71 MB |
| libarchive | 15.8 ms / 1.80 MB | 1.16 ms / 0.24 MB | 2.16 ms / 1.40 MB |

Cold/stable numbers are mixed and on curl noticeably noisy.
Detached wall time improves churn versus live but carries extra
construction work relative to the unsafe pointer prototype.
MA3244 tests constructing the compact ISO arena once instead of
building and replacing the wider intermediate array. No signed
writer, freshness across reopen, or default claim here.
