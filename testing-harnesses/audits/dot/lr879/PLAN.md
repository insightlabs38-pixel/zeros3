# LR879 · Verify the high-savings cache layout on longer histories

Follow LR878's measured cache census with actual synced containers.
Treat Three.js and Vue as calibration fixtures, not independent
holdouts. On disposable snapshots select frames up to 4 KiB and
require enough total benefit to matter: at least 25% of the whole
cache and 128 KiB of allocated file bytes saved. Confirm the
positive case byte-for-byte after disk reopen and make the negative
case leave the cache alone. This tests a gate on physical overlap
and exact bytes, not a cache format migration or default.
