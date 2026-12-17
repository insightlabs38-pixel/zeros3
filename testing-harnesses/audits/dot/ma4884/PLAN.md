# MA4884: native v3 batch holdout, guard small replies

Before composing a clean patch, test independent object inputs, retained
and missing items, four multiplexed clients, and cancellation. Keep the
two explicitly sized buffered controls. Compare envelope-only with composed.
The composed candidate adopts fresh typed
JSON item bytes only above 32 KiB and uses bounded outer emission only
for complete replies of at least 128 KiB. The small arm is an explicit
control: prove it cannot select the emitter. Test original admission:
exact-limit refusal still happens before outer response publication.

Do not treat MA4882's repeated object batch as evidence of fair
concurrent scheduling. Only add the clean producer if gains survive
the independent geometry exactly and under race.
