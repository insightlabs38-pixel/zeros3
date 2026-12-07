# MA349: Open-worker scratch geometry is not the full-layout table

**Limited; no default.** The lean worker already retains compact locator rows and reuses scratch between packs. Compare reducing power-of-two slack, dropping its prefix array in favor of record ordinals with a seeded full-digest hash, or both. The independent oracle checks every output locator record and path identity, reuse after growth and shrinkage, undersized footer hints, and exact late duplicate refusal. All variants passed, with race on the smaller-capacity and combined arms.

Six rotated 65,536-row native confirmations:

| Arm | First worker B/op | Reused-worker wall median | Full shared open B/op |
|---|---:|---:|---:|
| Stock | 3,408,520 | 2.49 ms | 25,269,480 |
| Smaller capacity | 1,835,656 | 2.63 ms | 23,696,394 |
| Ordinal without prefix | 1,311,368 | 2.94 ms | 23,174,001 |
| Both | 787,080 | 3.10 ms | 22,646,561 |
| Stock repeat | 3,408,520 | 2.49 ms | 25,269,221 |

The combined arm saves first-pack and whole-open allocation, but not steady repeated worker CPU. Whole open latency is noisy and shows no clear win after accounting for the repeat. This worker is reused over many packs in normal deployments, so neither the 24% steady regression nor the assumption of one large cold pack justifies promotion. Continue toward a tag packed into the existing ordinal slot so the common collision check need not follow every occupied slot into the retained array.

Start on MA348 SHA-256 1893773d977f5b3d6c954278a04eaf476b27fe6d330dd5a92f8791af34221c70. Apply each patch independently; evidence/variants.tsv records exact results. Compile with both files in code/. For native tests set MA349_SIGNED_FIXTURE to the closed MA344 fixture and MA347_NATIVE_PACK to its pack. Discovery GOMAXPROCS=2, GOGC=73, 55 ms ×4; confirmation six alternated rounds, 65 ms worker and 85 ms shared-open. aggregate.py reproduces medians. No portable format, liveness or parser change was selected.
