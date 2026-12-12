# MA2244: First upload-buffer lifetime assay was inconclusive
Real zstd and curl archive histories, three ordered/interleaved rounds each.
Modes compare the 2 MiB singleton threshold, 4 MiB, and 4 MiB with a deliberate
whole-buffer retention until after independent readback as a sensitivity control.
All 18 uploads/offloads reproduced the prior exact publication and restore checks.

This test used forced GC immediately after each PUT and after independent full
verification. It established that these checkpoints are measurable, but this
particular instrument did not reliably resolve the deliberately retained 2–4 MiB.
The endpoint shared the same process and heap, and a zero-initialized maximum
unintentionally clamped negative live deltas. Do not use these data as a bound or
as evidence for enabling 4 MiB. Use a separate real origin process and retain
negative deltas before making a comparative live-retention claim. Forced-GC wall
times are not performance measurements.
