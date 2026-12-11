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

## Journal frame preparation

- [MA1305](../MA1305/RESULT.md) prices an allocation-free canonical UUID
  check; [MA1307](../MA1307/RESULT.md) is its qualified add-on to MA1299.
- [MA1306](../MA1306/RESULT.md) shares one ID slice per frame, avoiding
  thousands of small allocations on wide inputs. A frame-per-ID case
  is effectively unchanged.
- [MA1308](../MA1308/RESULT.md) is the qualified flat builder add-on to
  MA1307. Its cumulative standalone form is an alternative to stacking
  the matching add-ons. Frame bytes and replay remain identical.

[MA1309](../MA1309/RESULT.md) compared actual durable apply on
checkpoint copies: identical grown journals and survivors; small
allocation savings, no consistent whole-apply speedup.

[MA1311](../MA1311/RESULT.md) measures the live encoded-frame staging
cost. [MA1312](../MA1312/RESULT.md) qualifies a streaming memory
alternative on top of MA1308, including crash boundaries. Its small
case timing is mixed, so do not treat it as a default speedup.

[MA1314](../MA1314/RESULT.md) confirms about 1.16 MB less additional
live heap at the first real frame (production 256 KiB target), with
higher total allocated bytes and no consistent apply-time win.
