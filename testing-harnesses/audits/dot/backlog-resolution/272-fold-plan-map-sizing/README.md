# Native folded journal map sizing study

Held reference, no native patch. DF147 exact engine. Native sealed history from 4,096 puts each, using real CLDR-derived bodies and 16 hot, 512 mixed or 4,096 unique keys. Reference changes only newest-map initial capacity. Every plan bitset and estimate compared against actual production planner; deep verification passes. Four interleaved repeats of 16 plans each.

Allocation at 16 keys: 12.91 MB original, 12.90 MB measured live-key hint, 19.17 MB all-row hint. At 512: 13.70→13.01 MB live hint versus 18.52 MB raw rows. At 4,096: 19.32→13.12 MB live hint, median wall approximately 29→20 ms. Live count is only a hint, not a historical cardinality bound; partial windows and high churn can diverge sharply from current namespace. Do not use raw-row hint by default. A bounded adaptive or observed-window estimate merits independent study on actual partial folded histories and concurrent workloads. No native behavior change.
