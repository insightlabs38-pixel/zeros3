# MA2386: exact small-pack merge plan mechanics on DF85

Compare two stock arms, compact stable sorting by timestamp plus original pack ordinal, and the same compact order with a rolling eight-pack byte sum. Preserve tier, file-time and lexical tie ordering, existing selected exclusions, exact weights, and chosen pack IDs. The synthetic selector fixture uses real local filesystem stat calls, includes ties and missing stat entries, and does not claim end-to-end maintenance performance. Only pursue a clean variant if planner cost moves beyond the stock split; no change to merge fan-in, rent policy or live accounting. Pending.

## Result

All ordered pack choices, tier handling and merge weights matched. On 512 actual filesystem entries, compact sorting used 5–15% less selector CPU than the two controls. On 4,096 timestamp ties/missing-stat controls it used 20–22% less CPU; on 4,096 normally ordered timestamps the gain was about 5%. Allocated bytes fell 1–6%. The rolling sum did not improve the broad envelope and raised CPU on the largest sorted case, so it is not carried to the next test. MA2388 verifies the compact sort on physically sealed packs and independent applied maintenance runs. No full maintenance speedup claimed from this fixture.
