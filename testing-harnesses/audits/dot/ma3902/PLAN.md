# MA3902: existence of a tail win against current remote defaults
MA3860 and MA3884 intentionally isolate scheduled tail hints by
disabling demand readahead, hedging, and adaptation. Do not confuse
their stock control with the shipped default configuration. Repeat
the four-origin-slot shared-egress experiment with the isolated
profile, current readahead only, and all three current knobs enabled.
Measure foreground latency and total drained bytes separately.
Verify exact returned bytes, accounting and zero outstanding work;
a difference in valid transfer volume is a result, not a fixed-wire
assertion under enabled features. No production change or promotion.
