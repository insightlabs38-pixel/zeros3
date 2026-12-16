# MA4414: identical quiet roster avoids classification copies
All fallback decisions matched the existing classifier for missing class
entries, same-count changed roster, old/new transients and unknown flip
state. On eight isolated stable calls at 4,096 slots, 6.82 MB to no
measured allocations; 32,768 slots 54.55 MB to none. Timing is for a
preloaded planning kernel only. Warm reuse retains one ordered roster
(~4 bytes per pack) alongside incumbent class storage. Validate real
positive and invalidation cases before recommending this candidate.
