# MA2620: disjoint authority holdout under slow-head skew

MA2619 schedules duplicate alias suppression in listing order.
Use three genuinely distinct signed native closures, one first
source descriptor delayed by 55 ms and one unrelated later
export by 110 ms. Compare duplicate ungated controls with the
ordered admission candidate in the same test binary; record
early independent work and total transfer time. The old route
uses the exact same signed export/import implementation.
If preserving unrelated overlap fails, do not promote this
strict gate as the default even if its alias-wire holdout wins.

All 12 signed runs preserved exact bodies, versions, three
exports and matching statistics. In all eight ungated runs,
the independent slow export began before the first descriptor
settled. It never did in the four strict-gate runs. Median
wall was 116.6/115.7 ms stock versus 172.0 ms gated. One
stock outlier hit 213.6 ms; the overlap measurement itself
was consistent. Reject the strict gate as a general default.
