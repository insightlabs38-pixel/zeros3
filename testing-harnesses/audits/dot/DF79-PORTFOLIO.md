# ZeroS3 DF79 audit handoff

Pin: `research/next` DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`; `zeros3.go` blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Published to `audit/dot` only.

[Reproduce the tested source, fixtures, and selected checks](REPRODUCE-DF79.md) from a fresh checkout.

## Qualified integration points

- **Start here: [MA1851 combined raw and plain carry patch](MA1851/)** supersedes the overlapping carry components with one stamp. Seventeen focused tests, sixteen race checks, both Linux builds. [MA1861 independent A/B](MA1861/) matched physical pack digests and signed ranges across four layouts.
- **Earlier [MA1831 combined storage carry patch](MA1831/)** integrates MA1808, MA1821, MA1824, MA1826, and MA1827 with one stamp. Twelve focused tests, eleven race checks, amd64/arm64. Do not apply the overlapping standalone patches below as well.

- [MA1808 early bundle](MA1808/): ready CAS shards, unified writer buffer ownership, stable capped repack ranking, explicit raw staging-budget planning. Ten focused tests, nine race checks, amd64/arm64.
- [MA1821 carry bundle](MA1821/): private exclusive raw-stage descriptors, borrowed candidate batches, scoped carry workspace reuse. Eight focused tests, seven race checks, amd64/arm64.
- [MA1824 exact packed-only preflight](MA1824/) and [MA1826 raw final-read scratch](MA1826/): separate qualified supersets of MA1815, not of one another. Both retain mandatory existing verification and fsync/retirement ordering. Both tested the real offline wrapper.

- **Separate candidates:** [MA1855 scoped serial and parallel raw staging](MA1855/) supersedes MA1838 and overlaps MA1831. [MA1839 bounded DEFLATE verification scratch](MA1839/) is standalone. [MA1850 exact-group dictionary coverage](MA1850/) supersedes the simpler [MA1847 bitmap](MA1847/); [MA1848](MA1848/) measures its native cold effect. [MA1857](MA1857/) reports the deep-verify raw read prototype, not a qualified patch yet.

Each standalone patch applies to the pinned engine at zero fuzz and has its own regenerated producer source stamp. Do not stack duplicate patches or apply conflicting stamp hunks. For a combined port, combine code changes, regenerate the source stamp once, verify the unchanged producer output sums and run focused/race checks. Combined qualification does not imply additive performance gains.

- **Verification portfolio:** [MA1870 combined ordinary deep Verify and sealed scrub](MA1870/) supersedes MA1869 and MA1852. [MA1873 independent A/B](MA1873/) checks both complete report digests and signed ranges. These overlap the raw-input scratch mechanism of the carry portfolio; do not blindly stack stamp or reader hunks.

- **Combined [MA1891 verification, sealed scrub, parity, and authority scratch](MA1891/)** supersedes the overlapping verification candidates as one exact patch. [MA1880](MA1880/) and [MA1889](MA1889/) remain independently usable. These patches do not change the parity wire format, report order, or default scheduling. Compare MA1870 when only ordinary Verify and sealed scrub are in scope.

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
- [LR611](LR611/) charges both parity size and expired packs held for reconstruction. [MA1886](MA1886/) shows that a one-pass prototype cut logical read bytes but not kernel-accounted physical read bytes in this cache regime. Neither changes the default.
- [LR612](LR612/) follows the Verify latency result through shared and separate processes on the same two CPUs. No automatic yield or worker policy change.
