# MA2482: use observed unique keys, not a sample, to grow sync rosters

MA2477 rejected generic capped and sampled initial sizes because of all-unique/slanted controls. Add an early progressive variant: begin with at most 4,096 entries; after processing the first sixteenth, switch to a full hint if at least three-quarters of those actual keys are unique. Copy only known membership, never alter descriptor order or first-use semantics. Compare duplicate stock and the prior controls, including an intentionally unrepresentative sample and delayed-distinct data. Preserve raw method outcomes even if the full reserve remains the best general default.

## Result
All method plans stayed exact. The early progressive arm retained the repeated-case 6.99→0.22 MB gain and avoided the sampled control's +6.78 MB on the misleading mostly-distinct shape (only +0.66 MB vs full reserve there). It still allocated +0.66 MB on ordinary disjoint lists and was slower than both stock medians on periodic and delayed-distinct lists. The real 658-reference holdout allocated identically in all arms. No default hint change; the already qualified descriptor reuse stands independently.
