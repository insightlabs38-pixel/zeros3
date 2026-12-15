# LR914: CPU accounting on separately compiled signed controls

Reuse the exact LR912 binaries where available. Alternate
stock-first and direct-first in four fresh signed pairs for
ext4 raw, SquashFS raw, sparse SQLite, and inert ext4 gzip.
Observe process user+system CPU with Bash's native time and
the fixture's separate PUT timer. Process CPU also includes
fixture reading, content hashing and exact signed readback:
it is not isolated PUT CPU. This is a new measurement, not
an attempt to call a noisy wall-clock regression a win.
The original signed verification, chunk order and physical
footprint checks remain. Run after the LR912 race gate.
