# DF34 ideas and hand-offs

| id | idea | mechanism | value seen / expected | cost | uncertainty | why deferred | next discriminating experiment |
|---|---|---|---|---|---|---|---|
| I1 | Destination-codec pricing for cold-bound records | price components with the codec their tier stores (LZRC + DF33 pack dictionary) instead of DEFLATE-6 when the tier policy sends their root class cold | measured: the model overstates delta savings under cold by 25% (dev) and 36% (F18 holdout); hot error <= 0.7% (`raw/attribution.txt`) | an LZRC trial per priced component (2-4x DEFLATE CPU) or a calibrated per-family ratio; dictionary effect is pack-level, not per record | high: an overstated saving only matters where it flips a choice (options near MinSaving 10%) | flips not yet counted; exact per-record pricing ignores the pack dictionary | per planned delta, LZRC+dict cost of its CDC alternative vs its payload on the F18 holdout; count options whose sign flips |
| I2 | Re-plan from CDC beside the incumbent (F19-I009) | one more search start per partition from the all-CDC selection, keep the better | F19: incremental states plan +47..+77% on some families | one local search per partition (~+50% search, search is ~10% of plan CPU) | medium: transition pricing (MigrationWeight) may justify some incumbents | needs an incremental-state harness (arrival passes + keep-last prune) to evaluate honestly | DF27 epoch trace on esb-elf / ng-mjs: planned bytes with and without the start, at equal MigrationWeight |
| I3 | Exact search on version partitions | branch and bound with the closure lower bound instead of plain enumeration | oracle: 0 regret on all 46 enumerable partitions; version partitions (6-8 nodes, > 65,536 combinations) unverified; F18-004 found -3.7% there with a candidate superset | bounded by a node budget | medium | enumeration at 2^22 did not finish in 6 CPU-min | B&B with admissible bound on the F18 holdout V families; regret vs global |
| I4 | Offer every node certain to stay a root (F18 N9 extension) | survivor-CDC and fixed roots as discovery candidates, not only the newest | N9 itself: -1.58% F18 holdout, 0 on DF34 holdout | encodes +1% | medium | needs a corpus where non-newest roots exist (pinned, survivorCDC) | `-order` newest with survivorCDC on rolling-retention stores |
| I5 | Fixed-overhead term in reports | the model omits ~2.0-2.4 MB of manifests/metadata per store (independent of selection) | explains planned vs final absolute gap; savings unaffected | none | low | cosmetic | add as a reported constant (DF35 metadata owns it) |

## Hand-offs
- **DF35 (metadata):** realized minus planned absolute bytes is selection-independent metadata (dev 1.96 MB, F18
  holdout 2.32-2.39 MB on 37-44 MB stores); savings agree within 0.7%.
- **DF36 (read work):** N9 raises the modeled whole-read cost on the F18 holdout (1150 -> 1300 us mean) with equal
  mean depth bound (2); measured read-back wall did not change beyond noise (2.15 vs 1.92 s for 3,028 versions).
- **DF37 (placement):** cold rebalance makes CDC stores 10-13% smaller but optimized stores only 5-6%; delta
  payloads gain little from LZRC + pack dictionaries. Any cold-aware planner must price this (I1).
- **Search:** the global search matches exhaustive enumeration on every partition small enough to enumerate (dev
  17/24, F18 holdout 29/39); remaining regret, if any, lives in version partitions (I3) or in path dependence (I2).
