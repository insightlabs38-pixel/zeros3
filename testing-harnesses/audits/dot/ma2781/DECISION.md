# Clean streaming seal comparison and exact-owner holdouts

Test standalone streaming comparison and together with MA2775
extent reuse. Keep the real second ReadAt and all checks. No decoder
reuse, no altered issue order, format, or physical write behavior.
Reuse the exact owner and extent test binaries from MA2776, and use
that identical owner binary for placebo.

Ten rotated rounds per group with actual default-width authority
history, light libarchive and timed signed handlers. Verify all
report/file digests, ordinary seal roster controls and opened
records. Require ≥10% whole-history allocation improvement from
combined versus extent alone, and reject promotion for >8% latency
or CPU loss in eight or more rounds on a supported native path
unless the identical-owner placebo shows an equivalent effect.
Retain measured code; formally seal further if the gate passes.
