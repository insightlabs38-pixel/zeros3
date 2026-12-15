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
