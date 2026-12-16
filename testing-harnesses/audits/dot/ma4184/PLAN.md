# MA4184: exact raw-pack probe prototype on a full real pack

Validate the finite-coordinate sampler from MA4170 against the verbatim
incumbent in the same binary. Fold live byte counting into the existing
filter pass, so the alternate fairly pays for filtering and locating
sampled records. Use fresh cloned entry lists for both arms; exclude the
clone from measured work because both paths load an entry list before
sampling. Measure actual pack reads and verified compression probes on
native 65k records, versus short/all-live and half-live controls, and
compare exact estimator bits, consumed read counts and errors.
No default promotion on indexing-only timing.
