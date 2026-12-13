# MA2817: reuse the expected index only on large compressed publication

The candidate streams the staged index and matches every checked row to
the writer's rows before reusing that array for the unchanged record
decode and physical body digest. The forced full-verification fallback
and established raw path remain in place. Owner and placebo use the
exact same executable. The independent candidate uses the 4,096-row guard.

**Strong allocation result; do not adopt the current candidate.** Across
both pack formats and all six pairs, 8,192 compressed records saved about
456–457 KB (15.8%) during publication. CPU was +1.4% V1 and −7.2% V2, while
the owner-only placebo was +7.6%/−5.9%; timing does not establish a speedup.
The 65,536-row raw controls had no allocation change but ran 7.9–10.5%
slower by paired CPU in the candidate binary. The placebo's raw ratios
were −6.0% and +0.5%. The guarded replacement is not taken on raw data,
so this test does not isolate whether code layout or another environmental
factor produced the difference. Preserve it as a release-blocking control.

All 108 complete packs and 1,296 signed responses matched within their
cells, with independent deep replay and exact file IDs. Any next clean
artifact should keep the expected-index helper out of the raw dispatch
and independently bracket the raw controls before claiming a win.
[Paired log](raw/paired.log.gz) · [summary](raw/summary.json).

[Caller scope](../PACK-THRESHOLD-SCOPE.md) also rules out this guard for ordinary non-holding CDC PUTs. Target a demonstrated eligible lifecycle before revisiting it.
