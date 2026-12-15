# Hosted structural gate cross-check

Deterministic legal Concat geometry: nonnegative member extents,
zero-length members, signed-64-bit-safe cumulative sizes, mixed
stored and legitimate externally derived roles. Old full scan and
right-edge stop produce exactly the same eligibility in all 131,072
cases. They visit the same number of members in 100,116 cases; the
early-stop variant saves 539,394 total checks, up to 92 in a case.
Given nonnegative lengths, once pos >= end, future members cannot
satisfy pos < end, including any zero members. Reproduce model with
`node eligibility-model.js`. This is a hosted logic and work-count
check, not a native speed or workload representativeness claim.
