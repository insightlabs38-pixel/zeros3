# DF69/70 tier maintenance: independent handoff

This is independent of the [repack/sampling work](DF69-70-PACK-MAINTENANCE.md).
Pinned integrated source `08fcb4bc81baa544ca6de6cd497847a66afe47a3`, no changes outside audit/dot.

| Stage | Measured evidence | Status |
|---|---|---|
| **Plan** | [MA1176](../MA1176/RESULT.md): large all-pack map 0.402×/0.122× CPU, sparse 128-ID lane loses | [MA1179](../MA1179/RESULT.md) large-all-only, normal and race passed |
| **Status** | [MA1177](../MA1177/RESULT.md): 25–26% fewer end-to-end allocated bytes, identical JSON | [MA1180](../MA1180/RESULT.md) binary report, normal and race passed |
| **Apply copy** | [MA1178](../MA1178/RESULT.md): 43% fewer allocated bytes on actual 32-pack moves; no device latency claim | [MA1181](../MA1181/RESULT.md) lazy copy reuse, normal and race passed |

[MA1182](../MA1182/PLAN.md) measures verified physical movement phases separately
before deciding whether more catalog work matters on apply. [LR444](../LR444/PLAN.md)
recognizes the existing persistent remote mirror and only keeps the narrowly
nonduplicate recall/re-offload costing question. Do not stack these patches or
promote a storage default just because a phase wins.

[MA1186](../MA1186/RESULT.md) independently qualifies their combination, with normal/race tests and Linux amd64/arm64 builds.
[LR444](../LR444/RESULT.md) explains why published placement traffic must be
charged alongside demand reads. [LR446](../LR446/RESULT.md) finds a full-read wire tie when the cache fits.
[MA1184](../MA1184/RESULT.md) separately qualifies binary offload planning.
[MA1182](../MA1182/RESULT.md) found copy and proof dominate at 256 real packs;
[MA1187](../MA1187/PLAN.md) and [MA1188](../MA1188/PLAN.md) now quantify the
separate copy/reverification scratch opportunities.
