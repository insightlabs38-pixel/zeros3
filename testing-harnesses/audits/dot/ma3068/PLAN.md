# MA3068 · Grouped LIST iterator and cursor ownership

DF94's LIST iterator allocates a replacement iterator and reconstructs a new
key buffer when it skips a delimiter group. Test retaining the page iterator's
private key scratch (without retaining old page references). Separately reuse
the already-owned response strings for the returned cursor and previous group
instead of copying scratch bytes on every emission. Measure both independently
and together, plus an unchanged A/A pair.

Use real paged namespace files, then exercise post-checkpoint deletes and
new/replaced keys. Compare signed HTTP/XML bytes and continuation tokens across
dense groups, mixed overlays, sparse groups, long flat names and empty ranges.
Isolate native method allocation and CPU from total HTTP timings; no storage,
format, page verification, group seek threshold or cursor behavior change.
