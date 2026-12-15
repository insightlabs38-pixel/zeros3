# MA3490: reproducible A/A/B timing controls
Extend the existing indexed-pair reader optionally with an independent
stock repeat and an expected count per group. Legacy A/B schema is
unchanged. Refuse duplicated arm labels or receipts, missing arms,
and a group whose expected comparison count is missing. Report how
often the candidate beats both stock copies, plus the range of
stock-to-stock ratios when the denominator is nonzero.

Synthetic validation covers legacy compatibility, a 2x stock
repeat, zero denominators, duplicates, missing arms and missing
indices. Regenerated the exact MA3470 and MA3476 medians from their
native logs; in particular the identical curl stock maximum 2.16218x
at 3 GiB is a calculated control, not a narrative estimate.
