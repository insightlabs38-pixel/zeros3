# MA3181 · Qualified compact manifest IDs for restore sessions

Apply the [engine patch](sealed-df9596-compact-snapshot-session-ids.patch)
on owner engine `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`; candidate
`a59a7c9129c2d01500f3597124a960ceb0977c9f`. The
[one-line fuzz accessor companion](snapshot-index-fuzz-accessor.patch)
preserves the existing deep equality check against owner test blob
`a65959bc9c734652e7fdf3d7b2ddc840274dbbb3`.
Both files reapplied and reversed exactly without fuzz.

Each normal/race phase matched 134 signed descriptors and fallback
results across legacy and paged snapshots, with 64 distinct actual
old manifest IDs per layout and overwritten current objects. Eleven
focused/race groups each, 6,534 fuzz executions and both Linux builds
passed. The 45% held Go heap reduction belongs to the separately
measured [MA3179 wide-session replay](../ma3179/README.md), not all
process workloads. Reply bytes, on-disk snapshot format, limits and
validation are unchanged. No latency improvement or key-arena change.
