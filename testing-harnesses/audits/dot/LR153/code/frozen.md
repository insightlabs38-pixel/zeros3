# Frozen LR153 placement replay

Inputs verified native DFS visit traces: seven LR148 histories and
three actual Git-tree snapshot versions plus an independent wide
mixed-history holdout. Read set and exact bytes never change.
Compare all-hash order, birth-cohort hash, birth-cohort walk order,
offline last-observed use, sharedness count, and exact current-root
membership bitmap. Sizes 64/256/1,024 KiB and every prefix expiry.
Measure slab visits/transition counts, FIFO-8 file opens, model 4 KiB
packed allocation plus no-live/fully-dead-aligned reclaim. Physical
results require a subsequent runtime study. Report storage footprints
and read proxy separately.

At 256 KiB the preferred simple plan needs at least 15% fewer FIFO-8
opens at initial union versus hash-order on both packed holdouts,
with at most 3% more final physical blocks than birth-walk. Otherwise
preserve Pareto points and no default. Last-use and bitmap are only
computed over a known retained history, not a future predictor.
