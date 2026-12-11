# DF69/70 history audit: tested work and porting order

Source: read-only `research/next` at
`08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
All receipts and alternatives are published on `audit/dot` only.

## Pruning plan

[MA1289](../MA1289/RESULT.md) guards ascending history and streams an
already-ordered namespace view instead of collecting/sorting keys.
Full decoding still dominated after checkpoint reopen.
[MA1291](../MA1291/RESULT.md) validated a projection of selected fields,
but an intermediate result slice regressed dense cases.
[MA1294](../MA1294/RESULT.md) appends directly into the final plan,
restores dense gains and confirms the result on mixed histories with
curl source names; reports and serialized journal frames are exact.
[MA1297](../MA1297/RESULT.md) retains the same gains with one validated
full/projected wire cursor. Full reification also used less allocation
in all three controls, with mixed small timing differences.

The clean [MA1298](../MA1298/RESULT.md) patch is the reproducible
engine port for the ordered prune planner and shared decoder. The test-only
prototype variants are evidence, not patches to stack.
[MA1302](../MA1302/RESULT.md) benchmarks that exact engine against a
legacy map/sort planner that also gets the shared full decoder.
[MA1304](../MA1304/RESULT.md) confirms the allocation benefit on a
4,096-key, 12,288-history-row checkpoint holdout. The same production
history codecs also passed [valid wire and CLI coverage](../MA1300/RESULT.md).

## Point resolution and frame apply

[MA1295](../MA1295/RESULT.md) resolves an exact retained version without
materializing the whole checkpoint-backed history. It still scans
and validates the complete row. This is the internal restore/replica
path, not a change to public S3 version support.
[MA1299](../MA1299/RESULT.md) is the qualified point port. Use its
add-on after exact MA1298, or its standalone patch instead of both.

[MA1296](../MA1296/RESULT.md) bounds temporary work in the pre-durable
prune frame resolution. Small/no-op live frames benefit, but dense
persisted resolution is effectively unchanged; no apply default.
