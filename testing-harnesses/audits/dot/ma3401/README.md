# MA3401: profile actual first-touch replay before another patch

MA3393's reserve manipulation targets only a pointer-slice growth.
Profile native shared reopen of identical persisted namespaces
with all keys versus one in eight keys overwritten in the suffix.
Keep exact oracle comparisons outside sampling, profile only reopen
and close on the verified DF104/105 engine, and record flat and
inclusive CPU separately. No attribution to disk or default policy
without a cold-cache control. Public receipts contain aggregate stack
symbols, not raw profiles. Use the result to choose, or reject, the
next typed history experiment.

## Result and control needed
Both native warm profiles sampled for about 2.6 s, with exact
checkpoint adoption and oracle results. In the dense fixture,
history decode was 16% inclusive; SHA-256, system calls and
hex encoding were prominent flat costs. In the sparse fixture,
segment scans and unit reads instead accounted for 40% and 28%
inclusive within the 71% shared-view path. Inclusive values
overlap and are not additive. The physical reopen paths differ
between these two snapshots, so neither elapsed time nor
allocation difference is attributable to key-touch density.
Next control: capture exact segment/seal/input layouts and hold
them fixed before evaluating another history parser or read policy.
