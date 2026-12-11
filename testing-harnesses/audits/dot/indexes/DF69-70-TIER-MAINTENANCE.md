# DF69/70 tier maintenance: independent handoff

This is independent of the [repack/sampling work](DF69-70-PACK-MAINTENANCE.md).
Pinned integrated source `08fcb4bc81baa544ca6de6cd497847a66afe47a3`, no changes outside audit/dot.

| Stage | Measured evidence | Status |
|---|---|---|
| **Plan** | [MA1176](../MA1176/RESULT.md): large all-pack map 0.402×/0.122× CPU, sparse 128-ID lane loses | [MA1179](../MA1179/RESULT.md) large-all-only, normal and race passed |
| **Status** | [MA1177](../MA1177/RESULT.md): 25–26% fewer end-to-end allocated bytes, identical JSON | [MA1180](../MA1180/RESULT.md) binary report, normal and race passed |
| **Apply copy** | [MA1178](../MA1178/RESULT.md): 43% fewer allocated bytes on actual 32-pack moves; no device latency claim | [MA1181](../MA1181/RESULT.md) lazy copy reuse, normal and race passed |

[MA1182](../MA1182/RESULT.md) measures verified physical movement phases separately; verified copy and proof dominate at 256 real packs. [LR444](../LR444/PLAN.md)
recognizes the existing persistent remote mirror and only keeps the narrowly
nonduplicate recall/re-offload costing question. Do not stack these patches or
promote a storage default just because a phase wins.

[MA1186](../MA1186/RESULT.md) independently qualifies their combination, with normal/race tests and Linux amd64/arm64 builds.
[LR444](../LR444/RESULT.md) explains why published placement traffic must be
charged alongside demand reads. [LR446](../LR446/RESULT.md) finds a full-read wire tie when the cache fits.
[MA1184](../MA1184/RESULT.md) separately qualifies binary offload planning.
[MA1182](../MA1182/RESULT.md) found copy and proof dominate at 256 real packs;
[MA1187](../MA1187/RESULT.md) reports copy reuse (441 → 173 MB cumulative allocation over 256 packs), not improved device latency. [MA1190](../MA1190/RESULT.md) adds proof workspace (173 → 79 MB); [MA1193](../MA1193/RESULT.md) isolates the allocation win.

[MA1195](../MA1195/RESULT.md) qualifies verification scratch independently, including exact signed, race, crash and adoption gates. [MA1200](../MA1200/RESULT.md) has the combined DF69/70 artifact and an optional add-on for MA1186, nine scoped groups in normal/race and both Linux builds. These patches do not modify remote cache policy.
