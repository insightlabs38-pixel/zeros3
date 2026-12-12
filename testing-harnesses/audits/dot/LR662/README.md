# LR662: admission matters more than smaller eviction units here
Uses LR649 extent positions with constructed hot/scanning phases.
Same equal physical-block model at 512 KiB, 1, 1.5 and 2 MiB;
compares object vs slab eviction and scan-slack-only admission.
No filesystem, user access trace, CPU or real device measurements.

At 1 MiB for the mixed curl trace: stock hot hits 84/288, aligned
layout/object LRU 126/288. Slab eviction (64–512 pages) still hit
126/288, and accepted more scan pages while evicting more often
on smaller slabs. Scan-slack-only instead hit 270/288 even in
stock layout. Zstd similarly saw 63/144→135/144 when restricting
scan eviction; merely changing slab size left hot hits at 63.

LR661 proves selective reclaim is possible on ext4, not that the
policy improves serving. This simulated mix favors protecting
hot reads independently from format; do not claim the same ratio
in deployments. The separate MA2026 native verification workload
tests a real scoped admission path.

`python3 replay-slab-budget.py ../LR649/native.log`
