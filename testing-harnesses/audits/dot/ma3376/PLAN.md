# MA3376: clean age planner qualification, not heuristic backoff

Extract the measured single-pass age arm and use shared time
and typed-field decoders for both new and incumbent paths.
The selected entries use the same field decoding as normal
history reads. Skipped entries still validate every field.
Uncertain ordering, inconsistent encoding and late errors
use the original decoder and error path.

No per-plan cooldown or proposed mode switch is included:
MA3374's later dense control was effectively flat either way,
while cooldown gave up mixed-density gains. Keep scope to
published age-filtered table rows; single-key/overlays stay
with the already-qualified paths. Qualify exact published
mixed populations, selective typed fields, fallback, snapshot
and recovery plus stamp, inverse and both builds. Hold any
general latency claim until repeated dense controls.
