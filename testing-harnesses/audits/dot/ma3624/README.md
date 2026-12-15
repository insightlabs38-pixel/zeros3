# MA3624: binary prune projection wins only on sparse cohorts
Prune consumes version id, hash, size, time, sequence and
reason, not built content-type/ETag strings or per-row
objects. Validates all underlying fields regardless of
selection, falling back to full decoding and original sort
on sequence wrap. Legacy time/identity and truncation
differential controls pass ordinary and race.

At 65,536 encoded rows, count mostly protected:
18.27 MB to 0.096 MB per decode/selection, about 15.2–15.5
to 2.49 ms. All protected 18.20 MB to effectively zero,
about 14.2–16.1 to 2.34 ms. All five pairs against both
stocks in both sparse cases. Half selected by date is a
negative control: 22.80 to 27.74 MB and no elapsed win.
No default. MA3630 tests actual merged checkpoint/overlay
plan and separates native whole-plan cost from this method.
