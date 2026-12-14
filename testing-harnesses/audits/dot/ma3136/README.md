# MA3136 · Real release holdout for optimizer scratch lifetime

Eight complete option graph comparisons matched on pinned curl and
CMake source histories. The lanes use 16 naturally changed paths
per family and compare a short and the default candidate policy.
All current bodies checked after reopening. The cold lanes disable
the plan cache; the primed lanes actually reused entries.

After delta generation the cold stock maps referenced 96,208 B of
raw descriptors for curl and 369,152 B for CMake, with either
candidate policy. Clearing at the validated last consumer left
zero references in the experiment. All primed controls already
held zero; their compared arms hit 32 curl or 40 CMake options.

This is real release evidence about the lifetime of reachable
scratch buffers, not a peak-RSS or CPU measurement. MA3127 covers
race and lifetime controls for the isolated change. MA3146 now
independently qualifies the clean patch rather than claiming an
improvement for warmed plan-cache passes.
