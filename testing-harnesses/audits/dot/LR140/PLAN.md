# LR140: Folded native listing seek crossover
Recheck MA10 iterator reuse on actual pagination. Compare threshold 8
with 1, 16, 32 and no jump. Check existing key order, markers, truncation,
common prefixes and overlay/tombstone semantics against a clean oracle.
Keep MA162/163 manifest scheduling and signing out of this work.
