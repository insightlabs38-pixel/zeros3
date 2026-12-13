# MA2672: reuse snapshot catalog hash scratch within one scan

DF89's warm memo still allocates a 256 KiB streaming buffer for every
frame and a separate bounded buffer for each paged memo. One catalog
scan now owns a lazy scratch buffer for both. Per-page limits and SHA-256
checks are unchanged. The proof that a page was checked is still local
to a single scan; neither bytes nor validation state are kept longer.

Three native benchmark rounds, warm catalog scan allocations:

| Snapshots | Stock | Shared scratch |
|---|---:|---:|
| Legacy, 12 | 3.16 MB | 273 KB |
| Legacy, 48 | 12.63 MB | 303 KB |
| Paged, 12 | 4.05 MB | 277 KB |
| Paged, 48 | 16.18 MB | 311 KB |

These 320-row snapshots share pages. Exact decoded/memo results, issue
streams, and all page callbacks matched stock. Six focus and six race
groups passed, including physical page rereads, frame changes, graph
marks, and the integrated snapshot/bundle/restore lifecycle. This is a
warm allocation result, not a cold scan, one-file, or process RSS claim.

Base DF89/DF90 engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Apply the standalone patch with zero fuzz. Candidate blob and the
scope-identical stock comparator are included; no format or API change.
