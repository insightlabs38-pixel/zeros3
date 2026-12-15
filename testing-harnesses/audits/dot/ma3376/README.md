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

## Verified qualification

Exact DF103 engine blob `94c27563ed8f2ad3332392f3410bf15defbbe707`.
Focused and race checks passed on actual published/reopened histories,
including mixed ages, cutoff equality, retained suffix, typed fields,
and fallback for nonstrict ordering and malformed input. Exact forward
and reverse patches and Linux amd64/arm64 builds passed. These are
correctness receipts; MA3377 independently prices ordinary history
decoding before recommending adoption.
