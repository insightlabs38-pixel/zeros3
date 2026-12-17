# MA4674 complete: cold-pack cohort label lifetime

Exact modeled-locator replay of the DF119/120 ownership rule. All 1,024
pack labels across five 65,536-root fixture shapes matched in both normal
and race, including duplicate roots, the 64-owner rule and ignore mode.

Ordinary median allocated bytes, stock → lazy labels: all-hot
2,905,752→284,032; sparse-cold 3,127,152→532,544; shared 3,776,288→1,487,840.
Fanned/duplicate-root allocation was essentially unchanged. Dropping maps
after classifying a pack shared cut retained labels 8,320→0 on the shared
case, not cumulative allocations, and slowed the fanned median in this
kernel. The first whole-path holdout should therefore test lazy labels
alone. This is not a production patch or offload-throughput result.
