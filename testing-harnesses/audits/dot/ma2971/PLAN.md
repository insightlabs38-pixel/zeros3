# MA2971 · Qualify the exact walk continuation without a test hook

Gate on the MA2970 native report. Clean standalone patch against
the exact DF92/93 owner. Independent deterministic regression:
remove the next sibling from the normal first-file classification
callback after the directory enumeration, not through a production
test hook. Require the later sibling or later nested directory
to count with the same exact unreachable subtotals. Keep all
non-ENOENT errors and the missing-root behavior. Run stats,
verification and integrated DF92/93 oracles normally and under
race, and both Linux targets. Do not modify GC decision rules.
