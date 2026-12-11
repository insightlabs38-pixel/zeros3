# MA1223: serial recall reuses its exact local verification workspace

**Advance the allocation patch.** Four alternating pairs each for
4 and 24 native cold packs, both bundled and unbundled. No change to
uncached scan windows, remote fetch API, copy/sync, SHA checks or
stub retirement. Read back every materialized pack and compared
physical bytes, checked the same plan and deep Verify, and matched
112 signed responses after reopen.

At 24 packs, median cumulative allocation went from 39.79 to 9.69 MB
unbundled and 46.05 to 9.73 MB bundled. Same 24 GETs and 25,556,529
origin bytes in every corresponding arm. Four-pack medians also
improved, with one noisy bundled allocation pair. CPU timings do
not support a general latency claim. This experiment borrows only
the MA1195 verifier on recall, not its tier copy or the bundling
scheduler. Advance a narrow port with bounded local lifetime.
