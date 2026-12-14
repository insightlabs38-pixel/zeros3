# MA3307: Borrowed shared-page buffer pays; worker pool is mixed

On DF99/100, compare existing shared snapshot pages with a
borrowed bounded buffer, independent of a persistent worker
group. The compare reads the full limited file even if earlier
bytes differed; it keeps native I/O error precedence. No page
is trusted by name or stat. Cold page writes remain unchanged.

Real ext4 snapshots, median allocation over four rounds:

| Entries (warm pages) | Stock | Borrowed buffer | Fixed workers | Both |
|---|---:|---:|---:|---:|
| 64 | 34 KB | 33 KB | 36 KB | 34 KB |
| 3,000 | 626 KB | 388 KB | 622 KB | 385 KB |
| 16,000 | 3.18 MB | 1.89 MB | 3.16 MB | 1.87 MB |

Clustered updates showed the same allocation pattern once their
pages were shared. Elapsed time was mixed against duplicate
stock; do not price a reliable speedup. Exact portable
descriptors, physical page sets and short/long/mismatch checks
passed ordinary/race. The in-flight writer crash cut retained
the earlier descriptor and swept unpublished pages in both lanes.
The cut counter is atomic in our separate test. Qualify only the
borrowed buffer; hold the broader worker change.

[Ordinary](raw/focus.log) · [Race](raw/race.log)
