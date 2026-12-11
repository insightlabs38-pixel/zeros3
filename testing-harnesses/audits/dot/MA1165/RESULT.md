# MA1165: owner-only counting does not require a second lookup

On pristine pinned DF69/70 plus the narrow diagnostic, DF70's original exact byte/accounting control passed **16/16 ordinary and 8/8 race** without modification. Earlier MA1156 found the original counter mismatch on pristine in 4/16 runs. Both this and MA1158 pass the same correctness gate.

Here a worker owning a prior speculative miss increments the shard counter directly without reacquiring the lookup lock; foreground ownership still performs its usual lookup. The speculative probe can still serve a verified hit. Logical piece inputs, integrity checks and wire bytes remain unchanged. This result does not select the lower-cost version: MA1166 compares original/re-probe/owner-only in one live-cache diagnostic. No production change.
