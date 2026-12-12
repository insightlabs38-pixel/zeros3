# ZeroS3 DF79 audit handoff

Pin: `research/next` DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`; `zeros3.go` blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Published to `audit/dot` only.

## Qualified integration points

- [MA1808 early bundle](MA1808/): ready CAS shards, unified writer buffer ownership, stable capped repack ranking, explicit raw staging-budget planning. Ten focused tests, nine race checks, amd64/arm64.
- [MA1821 carry bundle](MA1821/): private exclusive raw-stage descriptors, borrowed candidate batches, scoped carry workspace reuse. Eight focused tests, seven race checks, amd64/arm64.
- [MA1824 exact packed-only preflight](MA1824/) and [MA1826 raw final-read scratch](MA1826/): separate qualified supersets of MA1815, not of one another. Both retain mandatory existing verification and fsync/retirement ordering. Both tested the real offline wrapper.

Each standalone patch applies to the pinned engine at zero fuzz and has its own regenerated producer source stamp. Do not stack duplicate patches or apply conflicting stamp hunks. For a combined port, combine code changes, regenerate the source stamp once, verify the unchanged producer output sums and run focused/race checks. Combined qualification does not imply additive performance gains.

## Evidence and rejected defaults

- [LR589/LR591](LR591/): native ext4 empty directories retain real blocks, but returning streams pay to recreate them. Don't make empty-shard cleanup a new default.
- [LR594/LR595](LR595/): good retention boundaries can prevent repack writes; a single long-lived object or shared data can pin a large mostly dead segment.
- [LR596/LR598](LR598/): increasing the live cutoff can trade a large rewrite for little physical relief. Source bytes and staged replacement bytes are different caps.
- [MA1782](MA1782/) and [MA1787](MA1787/): unknown-length ingest and shared-pack retention are material, but one policy does not dominate on both. No upload or directory format change.
- [LR599–LR601](LR601/): more representative compression samples improve heuristic estimates, not hard staging bounds.
- [MA1807](MA1807/): the projected reader saves substantial allocations in its helper, but not enough in full maintenance. It is not in any qualified patch.
- [MA1825](MA1825/) and [MA1828](MA1828/): exact native results merit further qualification. Do not confuse test generators with the qualified patches above. [LR602](LR602/) documents the buffer ownership and durability constraints.
