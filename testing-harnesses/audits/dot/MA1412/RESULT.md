# MA1412: corrected descriptor-only offline staging

Standalone replacement for historical MA1400 on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`; do not apply MA1400 or stack this with the [combined MA1411 replacement](../MA1411/RESULT.md). This version leaves payload ownership unchanged. Choose it to isolate the descriptor change from the memory-only MA1401 or combined bundle.

The reuse gate is now `offlineRepack && !verifiedRaw`. The marker is set only in `Store.repack` under the two current offline paths: exclusive direct repack, and offline authority archive placement behind the mutating authority command's exclusive lock. Live maintenance never sets it. Each worker continues to use the existing verified CAS reader with at most eight worker-local handles; it closes them on exit or snapshot change. This is not a change to the ordinary online descriptor policy, codec, format, or liveness proof.

Scope table covers offline ordinary, verified-raw, online default (nil checkpoint), online budgeted and other replacement. Real native qualification includes staging ownership, exact pack IDs, live relayout, store lifecycle, recovery and Linux builds. The two-thirds open-call reduction comes from the earlier [MA1398 offline experiment](../MA1398/RESULT.md), not from a fresh timing claim.

Qualification passed: 19 normal and 19 race tests, both recovery cuts normal and race, both Linux builds, producer keys unchanged, and zero-fuzz reconstruction SHA-256 `786cd479151d752fe47e7d578404d24d05b6087cc3e63611a4d0317704f19783`. These are targeted receipts, not full root-suite qualification.
