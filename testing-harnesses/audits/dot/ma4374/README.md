# MA4374: exact signed SQLite body-only split-page clipping

A single page helper serves both existing whole-page reads and
range writes. When the requested slice excludes the reconstructed
four-byte prefix, validate it and return a slice of the same
authenticated component instead of rebuilding the full page.
Other paths, prefetching, representation wire format and checks
remain unchanged.

Preferred SQLite representation built from a genuine database with
overflow pages. Exact signed status/content-range/body for 140
structural ranges and the whole GET, independently normal/race.
One clean producer stamp, Linux amd64 and arm64 and forward/inverse
match the exact frozen DF117/118 owner. MA4364 measures the local
29% allocation win before this validation; no HTTP latency claim.
