# MA2095: conservative authority piece threshold

Standalone from pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Built engine `5210852d0a205f09d98606ddc4626a6260d89e0e`.
Reserve the complete parsed pointer roster at 64–2,048 pieces, not
MA2091's broader threshold. Batch canonical digest writes at 256
pieces as before. Exact proof, record, digest and layout are unchanged.
This avoids changing the small-list allocation shape given mixed
timing; MA2096 verified 4.4–23.5% allocation gains for 64–1,024
pieces on a separate signed zstd holdout, not a universal speed gain.

Tests cover both sides of both size cutoffs and compare exact legacy
program identities. Whole release lifecycle, race and platform checks
are in qualification.log. This **replaces** rather than stacks on
MA2091. To combine it with MA2094's read portfolio, change the original
reservation gate on a pristine combined candidate, regenerate source
stamps once and rerun the combined qualification.
