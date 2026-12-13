# LR748: bound the repeated-read side of a possible hybrid executor

The simple ring keeps only first-use results, and full reuse still
uses the old dense arrays. On the exact same DF87 schedules as LR747,
count how many repeated-read results must actually stay live after
the first use. A future hybrid could keep only those in a
scheduler-owned map while reusing the bounded first-read ring.
Record actual peak held entries and logical body bytes. The 256-byte
per-entry estimate is deliberately conservative, not measured Go RSS.
The unchanged per-read counts and temporary setup are separate.
No executor, read, identity, or error behavior is changed here.

Result: all 40 rows balanced exact use counts. Expanded raw-tar curl
needed at most six held entries; CMake needed one. The 119,904-read
CMake shard lane reused 6,432 reads over its lifetime but held only
one at a time. In the dense alias control, essentially every read
can be reused even while few are simultaneously held. A sparse-only
threshold is conservative, not an optimal estimate of benefit. The
native sparse-hybrid candidate and dense fallback are separate (MA2554).
