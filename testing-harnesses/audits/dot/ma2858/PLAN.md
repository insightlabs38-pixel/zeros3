# MA2858 — Price filtering before sorting physical pack directories

The normal directory scan sorts every entry before checking for pack
names. Compare stock against a hot-tier-only filter-before-sort arm
that drops unrelated names, then sorts only valid pack entries and
reserves their count. Keep warm/cold (including remote sidecar
registration) entirely on the same sorted path. Compare a separate
capacity-only arm and a combined arm; do not select just on clutter.

Use 4,096 real immutable V2 packs plus 4,096 and 16,384 unrelated
entries in disposable test directories. Require exact inventory
names, paths, order, tiers, and normal missing-path errors. Charge
directory reads and all allocations. No change to scan/DT validation
or physical-pack admission rules.
