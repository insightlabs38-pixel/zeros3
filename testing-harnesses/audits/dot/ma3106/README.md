# MA3106 · Stream checked persisted history into the graph delta

All 27 independent full-graph comparisons passed in each of the
focused and race phases. The projection used two real persisted
history rows per selected mark. It preserved ordering, operation
counts, digest/UUID multiplicities and exact reachability. No
format or history changes.

At 768 retained versions, normal allocation fell from 1.20 MB to
736 KB for append and from 727 KB to 498 KB for the post-prune step.
Small-row timing was noisy or slower, so do not select full
unconditional replacement. MA3114 qualifies just the wide row
path; the representation hint path still sees every root.
