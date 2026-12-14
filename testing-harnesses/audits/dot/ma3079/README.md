# MA3079 · Same-page fill sharing without false key collisions

All 768 signed burst pages matched normally and all 768 under race.
With 16 callers and 2 ms deliberately added to a cold fill, unshared
capture always performed 16 checked reads. Both fill options and
stock did one. The zero-delay lanes did one in all four arms.
A single injected transient failure was returned only to its actual
reader, not propagated to other readers.

When two distinct real pages were chosen to collide on one fixed
stripe, both were checked exactly once, but median injected elapsed
time was 4.53 ms striped vs 2.29 ms for the per-key table in eight
interleaved pairs. Do not infer device latency from the injection.
Advance only bounded per-key sharing on the first LIST seek. That
composition is MA3083; there is no product change in this trial.
