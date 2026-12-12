# ZeroS3 DF79 audit handoff

Pin: `research/next` DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`; `zeros3.go` blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Published to `audit/dot` only.

[Reproduce the tested source, fixtures, and selected checks](REPRODUCE-DF79.md) from a fresh checkout.

## Qualified integration points

- **Start here: [MA1831 combined storage carry patch](MA1831/)**. Integrates MA1808, MA1821, MA1824, MA1826, and MA1827 with one stamp. Twelve focused tests, eleven race checks, amd64/arm64. Do not apply the overlapping standalone patches below as well.

- [MA1808 early bundle](MA1808/): ready CAS shards, unified writer buffer ownership, stable capped repack ranking, explicit raw staging-budget planning. Ten focused tests, nine race checks, amd64/arm64.
- [MA1821 carry bundle](MA1821/): private exclusive raw-stage descriptors, borrowed candidate batches, scoped carry workspace reuse. Eight focused tests, seven race checks, amd64/arm64.
- [MA1824 exact packed-only preflight](MA1824/) and [MA1826 raw final-read scratch](MA1826/): separate qualified supersets of MA1815, not of one another. Both retain mandatory existing verification and fsync/retirement ordering. Both tested the real offline wrapper.

- **Separate candidates:** [MA1838 scoped raw staging](MA1838/) qualifies exact window sizing; it overlaps MA1831. [MA1839 bounded DEFLATE verification scratch](MA1839/) is a standalone compressed-carry candidate. [MA1840](MA1840/) verifies the experimental dictionary coverage improvements in real preset consolidation; no clean coverage patch is included here yet.

Each standalone patch applies to the pinned engine at zero fuzz and has its own regenerated producer source stamp. Do not stack duplicate patches or apply conflicting stamp hunks. For a combined port, combine code changes, regenerate the source stamp once, verify the unchanged producer output sums and run focused/race checks. Combined qualification does not imply additive performance gains.

## Evidence and rejected defaults

- [LR589/LR591](LR591/): native ext4 empty directories retain real blocks, but returning streams pay to recreate them. Don't make empty-shard cleanup a new default.
- [LR594/LR595](LR595/): good retention boundaries can prevent repack writes; a single long-lived object or shared data can pin a large mostly dead segment.
- [LR596/LR598](LR598/): increasing the live cutoff can trade a large rewrite for little physical relief. Source bytes and staged replacement bytes are different caps.
- [MA1782](MA1782/) and [MA1787](MA1787/): unknown-length ingest and shared-pack retention are material, but one policy does not dominate on both. No upload or directory format change.
- [LR599–LR601](LR601/): more representative compression samples improve heuristic estimates, not hard staging bounds.
- [MA1807](MA1807/): the projected reader saves substantial allocations in its helper, but not enough in full maintenance. It is not in any qualified patch.
- [MA1827 single-arena locator merge](MA1827/) is qualified and included above; [MA1825](MA1825/) isolates an approximately 10% full-operation allocation reduction in its native fixture.
- [MA1828](MA1828/), [MA1830](MA1830/), and [LR604](LR604/): the raw staging prototype cut total allocation and passed cancellation/race checks; sampled RSS was mixed. Do not infer memory or throughput gains beyond the tested scope. [LR602](LR602/) documents buffer ownership and durability constraints.
- [LR606](LR606/): one-epoch expiry hints were mixed against the nonpredictive headroom control; no new cleanup policy.
