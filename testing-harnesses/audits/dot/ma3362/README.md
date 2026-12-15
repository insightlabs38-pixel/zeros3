# MA3362: validated ordered prune planner, exact DF103 gate

Standalone DF103 engine `5fc8eaab47e91b2ccde32cfad6deb1bc086e0ce8`. Consume the already
sorted view and retain selection groups only. Read and fully
validate protected base-table rows without building individual
history entries. Use the original decoder if the checked-count
walk cannot prove them. Same point lookup, output ordering,
late error behavior and on-disk format.

Nine targeted normal and race groups, producer identity,
exact forward/reverse and Linux amd64/arm64 passed. Two native
controls verified protected/mixed/dense and single-key results
after real checkpoint reopen, then an old count-only reader held
across a live write and published generation swap. Exact kept
versions, counts and selected plan fields agreed.

[MA3354](../ma3354/README.md) measured the corresponding lab arm
(2.13 MB to 504 B and 1.53 ms to 0.32 ms in the fully protected
1,024-key published fixture). This is a standalone qualified
candidate, not a combined patch with MA3358.
