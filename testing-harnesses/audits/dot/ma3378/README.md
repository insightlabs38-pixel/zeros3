# MA3378: reuse the directory-sync negotiation roster

On exact DF103 the scanner owns one distinct chunk roster per
window. The planner copies surviving descriptors after destination
describe, but transfer still walks the original. Compact the
scanner-owned slice before either stage uses it. Preserve original
order, alternate holders, full digest/length validation, and solo
fallback. Compare all-live, mixed, and all-dead filters; exercise
existing signed overlapping windows, mutation, partial failure,
ambiguous commit and upload outcome accounting. Measure the
filter alone before making any whole-sync performance claim.

## Qualification
Twenty stable-order rosters (0 to 32,768 descriptors) matched the
original admitted set including alternate holders and all-failed.
The isolated in-place filter made zero allocations. Ten focused
ordinary and ten race groups passed, including native signed
fallback, overlapping windows, mutation and ambiguous outcomes.
Forward and inverse are exact, and both Linux builds passed.
No whole-sync timing claim. This patch is on DF103; current-owner
transfer is a distinct check.
