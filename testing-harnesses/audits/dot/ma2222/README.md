# MA2222: Compact per-pack ownership and reuse adjacent root labels

Compare a singleton-first owner-set representation, adjacent-root label reuse (scope.String matches the original formatting), and both. Selected offload planner unchanged. Held-out shape: two 192-key stores, three generations and a middle snapshot, true repacked cold candidates. The same ordered bundle membership, prune cohort strings and dry report matched in all 56 trials, including highly shared packs.

Compact-only did not lower allocation (1.000× each fixture) and wall ratios 1.050 / 0.966 were mixed. Root-label reuse avoided 192 repeated constructions per fixture, but lowered total allocation only 0.6%. Combined wall was 1.049 / 0.992, with no reliable improvement. Keep the implementation experiment for reference and select neither change.
