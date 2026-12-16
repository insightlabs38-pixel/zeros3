# MA4238: keep only the authenticated window crossing an output split

MA4226's 1 MiB per-body LRU removed decoder-level raw-base work without
changing source I/O. Keep the original per-call session and its normal
capacity. Carry at most one already-verified *target* window, selected
from the sorted tensor bounds at the exclusive output endpoint, not from
worker-dependent recency. Seed only a next call that starts exactly at
that endpoint. No cache across readers; nothing retained for a gap,
exact boundary, EOF, failed decode, or a wider-than-256 KiB window.
No change to authority's existing piece cache.

Before measuring elapsed time, compare 1 MiB matched fresh/LRU and
stock-session 256 KiB carry on exact MA4226 fixture offsets; the paired
stock original-cap lane is the carry control. Verify signed/archive
parity, byte/call boundaries, both window geometries, nonadjacency, error
clear, half-open/gap/end boundaries and multiworker ownership. If source
is unchanged but decoder work is lower, measure CPU and retention,
not cap×requests as a guaranteed heap bound. Experimental only.
