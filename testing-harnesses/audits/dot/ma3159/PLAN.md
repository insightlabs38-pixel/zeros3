# MA3159 — isolate why partitioned joint pricing still scans

MA3149 corrected the missing partition and showed exact choices, but
per-operation zero-crossing invalidation still made 838 complete scans
at each tested weight. Inspect two possible remaining causes: the storage
charge for changing metadata, and temporary removal/readdition of a piece
inside one option change.

Compare stock, metadata-independent cache with per-crossing invalidation,
and exact net-membership cache. Membership is a private bit per component
relative to the last priced forecast, toggled on zero crossings, not a
hash. A zero diff is exact even after cancellations. Reset when a full
forecast runs. Metadata is read at every score as a separate additive
charge; rewrite arithmetic and the placement sequence remain unchanged.
Verify exact full cost/rewrite, selected options and reported state, with
real partitioned owner graphs and normal/race receipts. Measure counts
and bitmap size first. No timing, RSS or default recommendation before
an independent release holdout.
