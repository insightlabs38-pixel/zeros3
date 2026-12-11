# MA1219: exact clean bundle patch under overlapping signed reads

The byte-identical MA1213 source passed normal and race with four cold
restarts each at 2 and 64 MiB. In every restart three readers began an
overlapping whole, interior and prefix request against the same bundled
SQLite archive and bounded loopback origin. All 24 signed responses
per run matched, and pending work settled.

When a valid same-object plan encountered a manually occupied ahead
budget, the helper returned to the caller before making a GET. Real
overlap path reads also produced nonzero pending-fill waits. Wire bytes
were exact at 64 MiB; some high-cap passes used one GET, others used
the ordinary multi-GET path depending on which reader started first.
No guarantee of one GET under contention, and no latency claim. This
adds evidence to MA1213 without changing its patch.
