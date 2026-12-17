# LR1180: hold wide extrema against frozen Gear on public release pairs

Use exact parent Gear table and scanner, extracted from DF123/124 source.
Match mean and p95 chunk sizes on the earlier curl release pair, independent
of dedup and runtime. Keep selected pivots frozen on newer curl and CMake.
Test compressed gzip files and their decompressed TAR views separately.
Verify actual reused bytes across releases after SHA-256 and byte equality,
box overlap on every candidate cut, mean/p95 and runtime separately.
A large mean/p95 mismatch on holdout is a limit, not a free win.
This is isolated boundary and reuse evidence, not physical ZeroS3 storage,
signed-transfer speed, simultaneous writes, or any format recommendation.
